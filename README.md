# Taskpilot

Uma aplicação web full-stack em **Go** com um **agente de IA** que gerencia tarefas por conversa, rodando com **Llama local e de graça** via Ollama.

Feita com [Laravel for Go](https://laravel.com/go/docs) (backend), **React + Inertia + Tailwind** (telas) e [LangChainGo](https://github.com/tmc/langchaingo) (IA).

> "Crie a tarefa *Revisar deploy* no projeto Infra para mim, para sexta."
> O agente procura o projeto, descobre quem é "mim", resolve "sexta" para uma data, cria a tarefa e você recebe um e-mail.

## O que tem aqui

| | |
|---|---|
| 🔐 **Login** | Autenticação por sessão, com proteção contra força bruta |
| 👥 **Usuários** | CRUD completo; cada usuário novo recebe um e-mail de boas-vindas escrito pela IA |
| 📁 **Projetos** | CRUD com contagem de tarefas; apagar um projeto apaga as tarefas dele |
| ✅ **Tarefas** | Status, responsável, prazo e filtro de atrasadas; quem recebe uma tarefa é avisado por e-mail |
| 🤖 **Assistente** | Chat com um agente que lê e altera projetos e tarefas usando *tools*; os resultados aparecem como tabelas e cartões |
| 🔔 **Notificações** | Registro de tudo que foi enviado, com fila, retries e status |

### Como é organizado

O projeto segue o **Action Pattern** em camadas, com eventos e listeners:

```
handlers / commands / jobs / listeners / ai/      ← só adaptam a entrada
                         │
                         ▼
                     actions/                     ← todas as regras de negócio e escritas
                         │
                         ▼
            models / mails / services             ← domínio e infraestrutura
```

Tudo de IA fica em `ai/`, cada um na sua pasta (`ai/taskassistant/`, `ai/welcome/`). As tools deles chamam as mesmas actions que as telas.

Criar uma tarefa pela tela ou pelo agente passa pela mesma `actions.CreateTask`, e o e-mail sai por um listener do evento `model.Created[Task]`. Detalhes em [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Stack

| Camada | Tecnologia |
|---|---|
| Backend | Go 1.27 + Laravel for Go |
| Frontend | React 19, TypeScript, Inertia 3, Tailwind 4, Vite+ |
| Banco | PostgreSQL 17 (Docker) |
| Fila e cache | Banco de dados (Redis disponível no Docker) |
| E-mail local | Mailpit (Docker) |
| IA | LangChainGo + Llama 3.1 no Ollama (ou Groq / Claude) |

## Pré-requisitos

- [Go](https://go.dev/dl/) **1.27+**
- [Node.js](https://nodejs.org/) **22.18+, 24.11+ ou 26+**
- [Docker](https://www.docker.com/) com Docker Compose
- [Ollama](https://ollama.com/download)

## Setup rápido

Já tem tudo instalado? São estes comandos, explicados um a um logo abaixo:

```bash
git clone https://github.com/sahdoio/lara-go-agents.git taskpilot && cd taskpilot
cp .env.example .env && go run . key:generate
docker compose up -d
npm install
ollama pull llama3.1
go run . migrate --seed
npm run dev
```

Abra http://localhost:8001 e entre com `test@example.com` / `password`.

## Rodando passo a passo

**0. Baixe o código**

```bash
git clone https://github.com/sahdoio/lara-go-agents.git taskpilot
cd taskpilot
```

**1. Configure o ambiente**

```bash
cp .env.example .env
go run . key:generate
```

O `.env.example` já vem pronto para rodar local, com Ollama como provedor de IA. O `key:generate` preenche o `APP_KEY`, que protege a sessão e os cookies. O nome que aparece no app (`APP_NAME=Taskpilot`) também vem daqui.

**2. Suba o banco, o Redis e o Mailpit**

```bash
docker compose up -d
```

**3. Instale as dependências do frontend**

```bash
npm install
```

**4. Baixe o modelo de IA** (uma vez só, ~4,9 GB)

```bash
ollama pull llama3.1
```

Confira que o Ollama está rodando: `ollama list` deve mostrar `llama3.1`. O app do Ollama para Mac já deixa o servidor ligado; senão, rode `ollama serve` em outro terminal.

**5. Crie as tabelas e os dados de exemplo**

```bash
go run . migrate --seed
```

**6. Inicie a aplicação**

```bash
npm run dev
```

Isso sobe juntos, com recarga automática: o servidor Go, o worker da fila (que envia os e-mails) e o Vite (frontend).

**7. Use**

| O quê | Onde |
|---|---|
| Aplicação | http://localhost:8001, login `test@example.com` / `password` |
| E-mails enviados | http://localhost:8025 (Mailpit) |

Abra **Assistant** no menu e experimente:

- *"Quais tarefas estão atrasadas?"*
- *"Crie o projeto Marketing"*
- *"Crie a tarefa Revisar deploy no Infra para mim, para sexta"*
- *"Marque a tarefa do footer como concluída"*

> Se o Ollama estiver desligado, o app continua funcionando: o chat avisa que não conseguiu falar com o modelo e o e-mail de boas-vindas usa um texto fixo.

## Problemas comuns

| Sintoma | Solução |
|---|---|
| `connection refused` na porta 5433 ao migrar | O Postgres ainda está subindo. Espere `docker compose ps` mostrar `healthy` e rode de novo |
| `port is already allocated` no `docker compose up` | Outra coisa usa 5433, 6382, 1025 ou 8025. Mude `DB_PORT` / `REDIS_PORT` no `.env` ou pare o outro serviço |
| Erro de `APP_KEY` ao iniciar | Faltou `go run . key:generate` depois de copiar o `.env` |
| Tela em branco ou sem estilo | O Vite não está rodando. Use `npm run dev` (não só `go run .`), ou gere os arquivos com `npm run build` |
| O chat responde que não falou com o modelo | O Ollama está desligado ou sem o modelo: `ollama list` deve mostrar `llama3.1` |
| E-mails não chegam no Mailpit | O worker da fila não está rodando. O `npm run dev` já sobe ele; fora disso, `go run . queue:work` |
| Banco bagunçado | `go run . migrate:fresh --seed` recria tudo (apaga os dados) |

## Portas

| Serviço | Porta |
|---|---|
| Aplicação | 8001 |
| PostgreSQL | 5433 |
| Redis | 6382 |
| Mailpit (SMTP / caixa de entrada) | 1025 / 8025 |
| Ollama | 11434 |

## Comandos do dia a dia

| Comando | Para quê |
|---|---|
| `npm run dev` | Rodar tudo em desenvolvimento |
| `go test ./...` | Testes (não chamam a IA de verdade) |
| `go vet ./...` / `gofmt -w .` | Verificar / formatar o Go |
| `npm run types:check` / `npm run check` | Verificar tipos / lint do frontend |
| `go run . migrate:fresh --seed` | Recriar o banco do zero |
| `go run . route:list` | Listar as rotas |
| `go run . list` | Todos os comandos disponíveis |

Com a CLI `laravel` instalada, `laravel <comando>` equivale a `go run . <comando>`.

## Trocar o modelo de IA

No `.env`:

```env
AI_PROVIDER=ollama      # ollama | groq | anthropic | none
AI_MODEL=llama3.1
```

| Provedor | Custo | Observação |
|---|---|---|
| `ollama` | Grátis, local | Padrão. Outros modelos com tools: `llama3.2`, `llama3.3`, `qwen2.5` |
| `groq` | Plano gratuito | Llama 70B na nuvem; precisa de `AI_API_KEY` |
| `anthropic` | Pago | Claude; precisa de `AI_API_KEY` |
| `none` | — | IA desligada |

Mais em [docs/AI.md](docs/AI.md).

## Documentação

| Documento | Conteúdo |
|---|---|
| [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) | Camadas, Action Pattern, eventos e listeners, checklist de funcionalidade nova |
| [docs/AI.md](docs/AI.md) | LangChainGo, os agentes, as tools e como adicionar um agente ou uma tool |
| [docs/GUIDE.md](docs/GUIDE.md) | Tour completo: rotas, telas, notificações, banco |
| [docs/DEPLOY.md](docs/DEPLOY.md) | Como colocar em produção |
| [AGENTS.md](AGENTS.md) | Regras para agentes de código (Claude Code, etc.) |

## Licença

[MIT](LICENSE.md)
