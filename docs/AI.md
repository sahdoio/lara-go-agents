# IA no projeto: LangChainGo e o agente de tarefas

Guia de como a IA entra nesta aplicação: o que é o LangChainGo, o que ele faz aqui, como funciona o agente do **Assistant** e quais arquivos olhar.

## Resumo

- **LangChainGo é uma lib** (dependência Go), não um módulo nem um serviço separado: `github.com/tmc/langchaingo v0.1.15` no `go.mod`. Não roda nada à parte: é compilada junto no binário.
- O projeto usa **só o pacote `llms`** da lib: a interface `llms.Model` e os provedores `llms/openai` (para Ollama e Groq, que imitam a API da OpenAI) e `llms/anthropic` (Claude).
- **Modelo padrão: Llama 3.1 rodando local no Ollama**: grátis, sem chave, e aceita tools (necessário para o agente).
- **O loop do agente é nosso**, escrito à mão em `actions/assistant.go`. Não usamos `agents`, `chains` nem `memory` do LangChainGo. Assim o código fica curto, explícito e testável.
- **O agente é uma action**: mora em `actions/` como qualquer caso de uso; as tools são adaptadores que chamam outras actions (ver [ARCHITECTURE.md](ARCHITECTURE.md)).
- A IA aparece em **dois lugares**:
  1. **Texto do e-mail de boas-vindas**: uma chamada simples (um prompt, uma resposta).
  2. **Assistant**: um agente com ferramentas (tools) que lê e altera projetos e tarefas.
- **Sem LLM tudo continua funcionando** (`AI_PROVIDER=none` ou Ollama desligado): o e-mail usa um texto fixo e o chat responde que o assistente não está configurado ou que não conseguiu falar com o modelo.

## Onde olhar

| Arquivo | O que tem |
|---|---|
| `go.mod` | A dependência `github.com/tmc/langchaingo` |
| `services/services.go` | Escolhe o provedor pelo `AI_PROVIDER`, cria o cliente a partir do `.env` e guarda em `Services.LLM` |
| `bootstrap/app.go` | Registra os serviços na app: `Services: laravel.BuildServices(services.New)` |
| `actions/messages.go` | `WriteWelcomeMessage`: uso simples, um prompt e uma resposta |
| `actions/notifications.go` | Chama `WriteWelcomeMessage` ao entregar a notificação de boas-vindas |
| `actions/assistant.go` | `RunAssistant`: o loop do agente e o system prompt |
| `actions/assistant_tools.go` | As ferramentas que o agente pode usar e a validação dos argumentos |
| `actions/conversations.go` | `StartConversation` / `SendMessage`: grava mensagens, roda o agente e grava a resposta |
| `models/conversation.go` | `Conversation` e `Message` (histórico do chat, com as tools usadas em cada resposta) |
| `database/migrations/2026_12_02_230409_create_conversations_table.go` | Tabelas `conversations` e `messages` |
| `handlers/conversations/`, `handlers/conversationmessages/` | HTTP: abrir conversa, listar e enviar mensagem |
| `routes/web.go` | Rotas `conversations` e `conversations/{conversation}/messages` |
| `resources/js/pages/Conversations/Index.tsx` | Tela do chat (React) |
| `tests/feature/assistant_test.go` | Testes do agente com um LLM "roteirizado", sem chamar a API |
| `tests/feature/notifications_test.go` | Testes do e-mail de boas-vindas com `fake.NewFakeLLM` |

## Configuração

### Opção padrão: Llama local com Ollama (grátis, sem chave)

```bash
brew install ollama          # ou baixe em https://ollama.com
ollama serve                 # deixa o servidor rodando em http://localhost:11434 (o app do Mac já faz isso)
ollama pull llama3.1         # baixa o modelo (~4,9 GB, uma vez só)
```

No `.env`:

```env
AI_PROVIDER=ollama
AI_MODEL=llama3.1            # opcional; esse é o padrão
```

**Por que `llama3.1`?** O agente precisa de um modelo que aceite **tools** (tool calling). No catálogo do Ollama, os modelos com a tag *tools* aceitam; o `llama3.1` (8B) é o Llama gratuito com tools que roda bem num notebook (~8 GB de RAM livre). Alternativas gratuitas com tools no Ollama:

| Modelo | Tamanho | Quando usar |
|---|---|---|
| `llama3.1` (padrão) | 8B, ~4,9 GB | Bom equilíbrio |
| `llama3.2` | 3B, ~2 GB | Máquina mais fraca; erra mais nas tools |
| `llama3.3` | 70B, ~43 GB | Bem melhor, mas precisa de muita RAM/GPU |
| `qwen2.5` | 7B, ~4,7 GB | Não é Llama, mas costuma acertar mais as tools |

Para trocar: `ollama pull <modelo>` e `AI_MODEL=<modelo>` no `.env`.

> **Detalhe técnico:** o pacote `llms/ollama` do LangChainGo (v0.1.15) **não envia tools**. Por isso o projeto fala com o Ollama pela API compatível com OpenAI (`http://localhost:11434/v1`) usando `llms/openai`, que envia. `AI_BASE_URL` troca esse endereço (ex.: Ollama em outra máquina).

### Outras opções

| `AI_PROVIDER` | Custo | `.env` |
|---|---|---|
| `groq` | Llama na nuvem, plano gratuito com limite | `AI_API_KEY=<chave de https://console.groq.com>`; modelo padrão `llama-3.3-70b-versatile` |
| `anthropic` | Pago | `AI_API_KEY=sk-ant-...`; modelo padrão `claude-opus-5-5` |
| `none` | — | IA desligada; tudo usa os textos fixos |

`services.New` lê essas variáveis uma vez, quando a app sobe. Qualquer código acessa o cliente com:

```go
llm := services.From(ctx).LLM   // llms.Model, ou nil se a IA estiver desligada
```

`LLM` é a interface `llms.Model`, não um cliente concreto. Por isso trocar de provedor não muda nada em `actions/`, e os testes conseguem trocar por um fake.

## Uso 1: chamada simples (e-mail de boas-vindas)

`actions/messages.go`:

```go
message, err := llms.GenerateFromSinglePrompt(ctx, llm, welcomePrompt(user),
    llms.WithMaxTokens(4000),
    llms.WithThinkingEffort(llms.ThinkingEffortLow),
)
```

- Manda um prompt e recebe texto. Não tem histórico nem ferramentas.
- Se der erro (ou não houver chave), usa `defaultWelcomeMessage` e loga um aviso: **a IA nunca bloqueia o e-mail**.
- O texto é salvo em `notifications.body` antes do envio, então os retries reenviam o mesmo texto.

É o padrão a copiar para qualquer "gere um texto" (resumo, sugestão de título, etc.): uma função numa action, com fallback.

## Uso 2: o agente (Assistant)

### O que é um "agente" aqui

Um agente é um LLM que, em vez de só responder texto, pode **pedir para executar funções** (tools) e decidir o próximo passo com base no resultado. O ciclo:

```
usuário: "Crie a tarefa Revisar deploy no Infra para a Grace, para sexta"
   ▼
LLM ──► pede list_projects            ──► app executa, devolve JSON
LLM ──► pede list_users {search:Grace} ──► app executa, devolve JSON
LLM ──► pede create_task {...}         ──► app executa actions.CreateTask
LLM ──► responde em texto: "Criei a tarefa #12 ..."   (fim do loop)
```

O modelo nunca acessa o banco. Ele só **pede**, e quem executa é o nosso código, passando pelas mesmas actions e validações que as telas usam.

### Fluxo de uma mensagem

```
POST /conversations/{id}/messages
  └─ handlers/conversationmessages.Store
       └─ actions.SendMessage                     (actions/conversations.go)
            ├─ grava Message{role: user}
            ├─ carrega o histórico inteiro da conversa
            ├─ actions.RunAssistant(ctx, llm, user, history)   (actions/assistant.go)
            │    ├─ monta: system prompt + histórico + definições das tools
            │    └─ loop (máx. 10 rodadas):
            │         llm.GenerateContent(...)
            │         ├─ sem tool calls → texto final, sai
            │         └─ com tool calls → runTool para cada uma,
            │                             anexa resultados e repete
            └─ grava Message{role: assistant, content, tools: [nomes usados]}
```

Pontos do `actions/assistant.go`:

- **`maxSteps = 10`**: limite de segurança contra loop infinito.
- **`runTool` sempre devolve JSON** para o modelo, inclusive em erro (`{"error": "not found"}`), para que ele possa se corrigir em vez de a requisição quebrar.
- **System prompt** (`systemPrompt`): passa a data de hoje (para "sexta" virar uma data), quem é o usuário (para "eu" funcionar), manda procurar IDs em vez de inventar, pedir esclarecimento se houver ambiguidade e responder no idioma do usuário.
- **Recusa** (`StopReason == "refusal"`): responde uma mensagem fixa.

### As ferramentas (`actions/assistant_tools.go`)

| Tool | Faz | Chama |
|---|---|---|
| `list_projects` | Lista projetos | query direta |
| `create_project` | Cria projeto | `CreateProject` |
| `list_users` | Busca pessoas por nome/e-mail | query direta |
| `list_tasks` | Filtra por projeto, responsável, status, atrasadas | `actions.ListTasks` |
| `create_task` | Cria tarefa (avisa o responsável por e-mail) | `actions.CreateTask` |
| `update_task_status` | Muda status | `actions.UpdateTaskStatus` |
| `assign_task` | Atribui/reatribui (avisa por e-mail) | `actions.AssignTask` |

Cada tool tem:

1. **Definição** (`llms.Tool`): nome, descrição e JSON Schema dos argumentos. É o que o modelo enxerga, então **a descrição funciona como prompt**: diga quando usar e de onde vêm os IDs.
2. **Struct de entrada** com tags `json` e, se precisar, `Rules()` com as regras de validação do framework (`rule.Required`, `model.Exists[...]`, etc.).
3. **Função** `func(ctx, in) (any, error)` que chama uma action.

O helper genérico `tool[In]` faz o resto: decodifica o JSON do modelo em `In`, valida e, se for inválido, devolve `{"validation_errors": ...}` ao modelo (não é erro: o modelo lê e tenta de novo).

E-mails e outros efeitos colaterais **não estão nas tools**. `create_task` só chama `actions.CreateTask`; o e-mail sai porque o listener de `model.Created[Task]` reage (ver "Notifications" no [GUIDE.md](GUIDE.md)). Então criar pela tela ou pelo agente dá o mesmo resultado.

### Adicionar uma tool

Exemplo: uma tool `delete_task`.

```go
// 1. entrada + validação
type deleteTaskInput struct {
    TaskID int64 `json:"task_id"`
}

func (in *deleteTaskInput) Rules() validation.Rules {
    return validation.For(in, rule.Field(&in.TaskID, rule.Required))
}

// 2. função que chama uma action
func toolDeleteTask(ctx context.Context, in deleteTaskInput) (any, error) {
    task, err := model.Find[models.Task](ctx, in.TaskID)
    if err != nil {
        return nil, err // NotFound vira {"error":"not found"} para o modelo
    }
    return map[string]bool{"deleted": true}, DeleteTask(ctx, &task)
}

// 3. registrar em AssistantTools()
tool("delete_task", "Delete a task permanently. Confirm with the user before calling.",
    toolSchema(map[string]any{
        "task_id": toolProp("integer", "The task's ID."),
    }, "task_id"), toolDeleteTask),
```

Regras práticas:

- A regra de negócio fica na **action**; a tool só adapta.
- Descrições em inglês e objetivas; diga de qual tool vêm os IDs.
- Devolva dados úteis (o objeto criado/alterado), não só `ok`.
- Ações destrutivas: peça confirmação na descrição ou no system prompt.

## Testes sem chamar a API

Nenhum teste chama a Anthropic. Como `Services.LLM` é a interface `llms.Model`, os testes trocam o cliente:

- **E-mail de boas-vindas**: `fake.NewFakeLLM([]string{"..."})`, um fake que vem no próprio LangChainGo (`llms/fake`).
- **Agente**: `scriptedLLM` em `tests/feature/assistant_test.go`, que devolve respostas pré-definidas em ordem (`toolCall(...)`, depois `text(...)`) e guarda o que recebeu. Assim dá para testar o loop inteiro: o modelo "pede" `create_task`, a tarefa é criada de verdade no banco e a resposta final é gravada.
- **Tools isoladas**: `actions.AssistantTools()` e chamar `Run(ctx, argsJSON)` direto.

```bash
go test ./tests/feature/ -run Assistant
```

## Limites e próximos passos possíveis

- A resposta é **síncrona**: a requisição HTTP espera o agente terminar. Para respostas longas, dá para mover `actions.SendMessage` para um job e fazer streaming via Reverb.
- O histórico vai **inteiro** em cada mensagem. Conversas muito longas aumentam custo e latência; dá para resumir ou cortar mensagens antigas.
- Só as **mensagens de texto** são salvas (mais os nomes das tools usadas); os resultados das tools não são reenviados nas próximas mensagens. O agente consulta de novo quando precisa.
- Trocar de provedor ou modelo: `AI_PROVIDER` / `AI_MODEL` no `.env`; para um provedor novo, um `case` em `services/newLLM`.
- Modelos pequenos (8B) às vezes erram argumentos de tool. A validação devolve `validation_errors` e o modelo tenta de novo, mas pedidos complexos funcionam melhor com modelos maiores (Groq `llama-3.3-70b-versatile`).
