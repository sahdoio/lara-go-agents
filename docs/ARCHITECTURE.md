# Arquitetura e padrões

Este projeto segue o **Action Pattern** numa arquitetura em camadas, com **eventos e listeners** para reações e efeitos colaterais. Este documento é a referência; as regras curtas para agentes de código estão em `AGENTS.md` (seção *Architecture rules*).

## A regra principal

> **Toda regra de negócio e toda escrita no banco ficam em `actions/`.**
> Handlers, comandos, jobs, listeners e tools do agente só **recebem a entrada, chamam uma action e devolvem a saída**.

Assim a mesma regra vale venha a chamada de onde vier: tela, API, terminal, fila, evento ou agente de IA. Não há duas versões de "criar tarefa".

## Camadas

As dependências apontam para um lado só: **pontos de entrada → actions → models / mails / services**.

```
┌───────────────────────── Pontos de entrada (adaptadores) ─────────────────────────┐
│ handlers/   HTTP: valida, autoriza, chama action, responde                         │
│ commands/   terminal e agendamentos: lê argumentos, chama action, imprime          │
│ jobs/       fila: retries/timeout, chama action                                     │
│ listeners/  eventos: uma linha, transforma o evento em action ou job               │
│ ai/<agente>/   agentes de IA: prompt + tools que validam JSON e chamam action │
└───────────────────────────────────────┬───────────────────────────────────────────┘
                                        ▼
┌───────────────────────────── actions/ (casos de uso) ─────────────────────────────┐
│ CreateUser, CreateTask, AssignTask, RecordNotification, AddMessage…                │
│ Regras de negócio, escritas, transações, decisões                                  │
└───────────────────────────────────────┬───────────────────────────────────────────┘
                                        ▼
┌──────────────────────────────── Domínio e infraestrutura ─────────────────────────┐
│ models/     structs, tipos de valor (TaskStatus…), relações, policies              │
│ mails/      e-mails                                                                │
│ services/   clientes externos (LLM, etc.), lidos do .env em services.New           │
│ support/    infraestrutura (transporte SMTP…)                                      │
└───────────────────────────────────────────────────────────────────────────────────┘
```

| Camada | Pode | Não pode |
|---|---|---|
| `handlers/` | Validar (`r.Validate`), autorizar (`auth.Authorize`), ler dados para exibir, chamar action, renderizar/redirecionar | Criar/alterar/apagar registros, decidir regra de negócio, chamar API externa |
| `commands/` | Ler argumentos/flags, chamar action, imprimir resultado | Lógica de negócio, escritas diretas |
| `jobs/` | Configurar retries/timeout/`ShouldQueue`, chamar action em `Handle` e `Failed` | Lógica de negócio |
| `listeners/` | Filtrar se o evento interessa (`e.Changed("assignee_id")`), chamar action ou devolver um job | Lógica de negócio, mais que poucas linhas |
| `ai/` | Prompt, tools (schema JSON, validação, chamar action), orquestrar a conversa com o LLM | Lógica de negócio, escritas diretas |
| `actions/` | Tudo que é regra: escrever, decidir, orquestrar, chamar services | Conhecer HTTP (`*web.Request`, status, redirect), terminal ou fila |
| `models/` | Campos, tipos, relações, policies, hooks de consistência do próprio registro | Chamar actions, mandar e-mail, chamar API externa |

### Leituras em handlers

Uma consulta simples **só para exibir** (listar usuários paginados, contar registros no dashboard) pode ficar no handler: virar action seria uma camada sem ganho. Quando a leitura tem regra (filtros de negócio, "tarefas atrasadas", permissão), ela vira action. Exemplo: `actions.ListTasks`, usada pela tela de tarefas e pela tool `list_tasks`.

## Actions

Funções simples no pacote único `actions`, agrupadas por domínio num arquivo (`actions/users.go`, `actions/tasks.go`, `actions/notifications.go`, `actions/conversations.go`).

```go
// actions/tasks.go
func AssignTask(ctx context.Context, task *models.Task, assigneeID int64) error {
    return model.Update(ctx, task, db.Values{"assignee_id": assigneeID})
}
```

Regras:

1. **`context.Context` primeiro**, nunca `*web.Request`. Do handler passe `r` (ele implementa `context.Context`). Assim a action roda igual em handler, job, comando, listener ou teste.
2. **Função direta**, sem struct vazia nem interface. Entrada com muitos campos usa uma struct de entrada (`actions.NewTask`).
3. **Nome é o caso de uso**: verbo + substantivo (`CreateTask`, `DeliverNotification`, `AddMessage`).
4. **Devolve dados e `error`**. Nada de resposta HTTP, status ou redirect.
5. **Validação de formato fica no ponto de entrada** (`Rules()` no form ou no input da tool). A action garante as **regras de negócio** (ex.: "já enviado não reenvia").
6. **Efeitos colaterais de outro assunto não entram na action**: ficam num listener (veja abaixo). `CreateTask` não manda e-mail; quem manda é o listener de `model.Created[Task]`.
7. Hora atual com `date.Now(ctx)` / `date.Today(ctx)`, nunca `time.Now()`.
8. Nomes que podem colidir no pacote único levam o domínio como prefixo.

## Eventos e listeners

Usamos eventos para **reações**: "quando X acontece, faça Y". Quem causa X não precisa saber de Y.

O framework dispara sozinho eventos de model, que funcionam como os *observers* do Eloquent:

| Evento | Quando |
|---|---|
| `model.Created[T]` | depois de inserir |
| `model.Updated[T]` | depois de alterar; `e.Changed("coluna")` diz se a coluna mudou |
| `model.Deleted[T]` | depois de apagar |

Exemplo real, a cadeia do e-mail de boas-vindas:

```
actions.CreateUser
  └─ model.Created[User]          → listeners.SendWelcomeNotification → actions.RecordNotification
       └─ model.Created[Notification] → listeners.QueueNotificationDelivery → jobs.SendNotification (fila)
            └─ Handle → actions.DeliverNotification
```

Regras:

- **Listener tem uma ou poucas linhas**: filtra e chama uma action (`laravel.Listen`) ou devolve um job (`laravel.ListenQueued`).
- **Lento ou externo vai para a fila** (e-mail, API, IA): o listener devolve um job e o job chama a action.
- Registre todo listener em `listeners/listeners.go` (`listeners.All`).
- Agrupe listeners por domínio (`listeners/tasks.go`), não um arquivo por listener.
- Para lógica que precisa rodar **antes** e **dentro da transação** (ex.: gerar slug, impedir alteração), use os hooks do próprio model (`Creating`, `Updating`, `Deleting`). Use só para consistência do próprio registro, não para efeitos colaterais.
- Evento de domínio que não é de model (ex.: "pedido aprovado"): crie um struct em `events/` e dispare a partir da action.

## Agentes de IA

Tudo de IA fica em `ai/`, **um pacote por agente**. `actions/` guarda só as regras de negócio, incluindo as que os agentes usam.

```
ai/
  agent.go             ai.Run: o loop LLM ↔ tools, comum a todos os agentes
  tool.go              ai.Tool, ai.NewTool, Schema/Prop/Enum
  taskassistant/       o agente do chat de tarefas
    taskassistant.go   StartConversation, Send: grava mensagens via actions e roda o loop
    prompt.go          o system prompt
    tools.go           as tools: validam os argumentos e chamam actions
  welcome/             o redator do e-mail de boas-vindas (uma chamada, sem tools)
    welcome.go
```

Regras:

- **Agente é ponto de entrada**, como um handler: nada de regra de negócio nem escrita direta. Se a tool precisa mudar algo, ela chama uma action (`actions.CreateTask`). Se a action não existe, crie-a em `actions/`.
- **Cada agente tem sua pasta** com prompt, tools e função de entrada. O que serve a todos (loop, `Tool`, helpers de schema) fica em `ai/`.
- **Direção dos imports**: `ai/<agente>` → `actions` → `models`. `actions` só pode importar um agente que **não** usa tools (como `ai/welcome`, chamado por `actions/notifications.go`); importar um agente com tools criaria um ciclo, porque as tools importam `actions`.
- **Agente novo**: crie `ai/<nome>/` com `prompt.go`, `tools.go` (se usar tools) e a função de entrada que chama `ai.Run`. Chame-a de um handler, job ou listener.

Detalhes em [AI.md](AI.md).

## Checklist para uma funcionalidade nova

1. **Model e migration** em `models/` e `database/migrations/` (se houver dado novo).
2. **Action** em `actions/<domínio>.go` com a regra.
3. **Ponto(s) de entrada** chamando a action: handler (+ rota + página), comando, tool de um agente em `ai/<agente>/tools.go`…
4. **Reações** (e-mail, notificação, integração): listener em `listeners/<domínio>.go`, registrado em `listeners.All`; se for lento, job em `jobs/`.
5. **Testes** em `tests/feature/`: pelo ponto de entrada (HTTP), e a action ou o job direto quando fizer sentido.

## Revisão rápida (code review)

- Tem `model.Create` / `model.Update` / `model.Delete` fora de `actions/` (e de seeders/factories/testes)? → mover para uma action.
- Tem `if` de regra de negócio num handler, comando, job, listener ou agente/tool? → mover para a action.
- Action recebe `*web.Request` ou devolve `*web.Response`? → trocar por `context.Context` e dados.
- Action manda e-mail ou chama API de outro assunto? → evento + listener (+ job).
- Listener com mais que um filtro e uma chamada? → a lógica vai para uma action.
