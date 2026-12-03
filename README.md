# Taskpilot

A full-stack web application in **Go** with an **AI agent** that manages tasks through chat, running on **local, free Llama** via Ollama.

Built with [Laravel for Go](https://laravel.com/go/docs) (backend), **React + Inertia + Tailwind** (screens) and [LangChainGo](https://github.com/tmc/langchaingo) (AI).

> "Create the task *Review deploy* in the Infra project for me, due Friday."
> The agent finds the project, works out who "me" is, resolves "Friday" to a date, creates the task, and you get an email.

## What's inside

| | |
|---|---|
| 🔐 **Login** | Session authentication with brute-force protection |
| 👥 **Users** | Full CRUD; every new user gets a welcome email written by the AI |
| 📁 **Projects** | CRUD with task counts; deleting a project deletes its tasks |
| ✅ **Tasks** | Status, assignee, due date and an overdue filter; the assignee is notified by email |
| 🤖 **Assistant** | Chat with an agent that reads and changes projects and tasks using *tools*; the results show up as tables and cards |
| 🔔 **Notifications** | A log of everything sent, with queue, retries and status |

### How it's organized

The project follows the **Action pattern** in layers, with events and listeners:

```
handlers / commands / jobs / listeners / ai/      ← only adapt the input
                         │
                         ▼
                     actions/                     ← every business rule and write
                         │
                         ▼
            models / mails / services             ← domain and infrastructure
```

Everything AI lives in `ai/`, one folder per agent (`ai/taskassistant/`, `ai/welcome/`). Their tools call the same actions the screens do.

Creating a task from the screen or through the agent goes through the same `actions.CreateTask`, and the email is sent by a listener on the `model.Created[Task]` event. Details in [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Stack

| Layer | Technology |
|---|---|
| Backend | Go 1.27 + Laravel for Go |
| Frontend | React 19, TypeScript, Inertia 3, Tailwind 4, Vite+ |
| Database | PostgreSQL 17 (Docker) |
| Queue and cache | Database (Redis available in Docker) |
| Local email | Mailpit (Docker) |
| AI | LangChainGo + Llama 3.1 on Ollama (or Groq / Claude) |

## Prerequisites

- [Go](https://go.dev/dl/) **1.27+**
- [Node.js](https://nodejs.org/) **22.18+, 24.11+ or 26+**
- [Docker](https://www.docker.com/) with Docker Compose
- [Ollama](https://ollama.com/download)

## Quick setup

Already have everything installed? These are the commands, explained one by one below:

```bash
git clone https://github.com/sahdoio/lara-go-agents.git taskpilot && cd taskpilot
cp .env.example .env && go run . key:generate
docker compose up -d
npm install
ollama pull llama3.1
go run . migrate --seed
npm run dev
```

Open http://localhost:8001 and sign in with `test@example.com` / `password`.

## Step by step

**0. Get the code**

```bash
git clone https://github.com/sahdoio/lara-go-agents.git taskpilot
cd taskpilot
```

**1. Configure the environment**

```bash
cp .env.example .env
go run . key:generate
```

`.env.example` is ready to run locally, with Ollama as the AI provider. `key:generate` fills in `APP_KEY`, which protects the session and cookies. The name shown in the app (`APP_NAME=Taskpilot`) comes from here too.

**2. Start the database, Redis, Mailpit and Jaeger**

```bash
docker compose up -d
```

**3. Install the frontend dependencies**

```bash
npm install
```

**4. Download the AI model** (once, ~4.9 GB)

```bash
ollama pull llama3.1
```

Check that Ollama is running: `ollama list` should show `llama3.1`. The Ollama app for Mac keeps the server on; otherwise, run `ollama serve` in another terminal.

**5. Create the tables and sample data**

```bash
go run . migrate --seed
```

**6. Start the application**

```bash
npm run dev
```

This starts, together and with auto-reload: the Go server, the queue worker (which sends the emails) and Vite (frontend).

**7. Use it**

| What | Where |
|---|---|
| Application | http://localhost:8001, login `test@example.com` / `password` |
| Sent emails | http://localhost:8025 (Mailpit) |
| Traces (what the agent did) | http://localhost:16686 (Jaeger) |

Open **Assistant** in the menu and try:

- *"Which tasks are overdue?"*
- *"Create the project Marketing"*
- *"Create the task Review deploy in Infra for me, due Friday"*
- *"Mark the footer task as done"*

> If Ollama is off, the app keeps working: the chat says it couldn't reach the model, and the welcome email uses a fixed text.

## Running the tests

The tests use a real PostgreSQL, so the Docker database must be up:

```bash
docker compose up -d
go test ./...                                   # everything
go test ./tests/feature -run Dashboard          # tests whose name matches
go test ./tests/feature -v -run Assistant       # -v lists each test
go test -count=1 ./...                          # skip the cache
```

Your development data is safe: each test package uses its own copy of the database (`laravel_test_1`, `laravel_test_2`, …), and every test runs in a transaction that is rolled back. The AI is off in tests (`AI_PROVIDER=none`; the assistant tests use a scripted model), emails go to the log and the queue runs inline, so neither Ollama, Mailpit nor the worker is needed.

## Common problems

| Symptom | Fix |
|---|---|
| `connection refused` on port 5433 when migrating | Postgres is still starting. Wait until `docker compose ps` shows `healthy` and try again |
| `port is already allocated` on `docker compose up` | Something else uses 5433, 6382, 1025 or 8025. Change `DB_PORT` / `REDIS_PORT` in `.env` or stop the other service |
| `APP_KEY` error on startup | You skipped `go run . key:generate` after copying `.env` |
| Blank or unstyled page | Vite isn't running. Use `npm run dev` (not just `go run .`), or build the assets with `npm run build` |
| The chat says it couldn't reach the model | Ollama is off or missing the model: `ollama list` should show `llama3.1` |
| Emails don't reach Mailpit | The queue worker isn't running. `npm run dev` starts it; otherwise, `go run . queue:work` |
| Database in a bad state | `go run . migrate:fresh --seed` rebuilds everything (deletes the data) |

## Ports

| Service | Port |
|---|---|
| Application | 8001 |
| PostgreSQL | 5433 |
| Redis | 6382 |
| Mailpit (SMTP / inbox) | 1025 / 8025 |
| Jaeger (UI / OTLP) | 16686 / 4318 |
| Ollama | 11434 |

## Everyday commands

| Command | What for |
|---|---|
| `npm run dev` | Run everything in development |
| `go test ./...` | Tests (they don't call the real AI) |
| `go vet ./...` / `gofmt -w .` | Check / format the Go code |
| `npm run types:check` / `npm run check` | Typecheck / lint the frontend |
| `go run . migrate:fresh --seed` | Rebuild the database from scratch |
| `go run . route:list` | List the routes |
| `go run . list` | Every available command |

With the `laravel` CLI installed, `laravel <command>` is the same as `go run . <command>`.

## Observability: seeing what the agents do

| Where | What it shows |
|---|---|
| **Terminal** running `npm run dev` | One line per LLM call (`LLM call.`: agent, model, duration, tokens) and per tool (`AI tool call.`: tool, arguments, ok) |
| **Jaeger**, http://localhost:16686 | The trace of each message: the agent, each LLM call, each tool and, inside it, the SQL, listeners, jobs and email |
| **Database**, `messages` table | Each reply's `tool_results`: tool, arguments and result |

**Jaeger** is an open-source tracing UI that runs in Docker with the rest of the stack. It shows each request as a timeline of steps, so you can see which tools the agent called, with which arguments, what each one triggered, and where the time went. To use it, open http://localhost:16686, pick the **lara-go-agents** service, click **Find Traces**, and open a `POST /conversations…`. What it is, what it's for, and a step-by-step guide are in [docs/AI.md](docs/AI.md#2-traces-jaeger).

## Switching the AI model

In `.env`:

```env
AI_PROVIDER=ollama      # ollama | groq | anthropic | none
AI_MODEL=llama3.1
```

| Provider | Cost | Notes |
|---|---|---|
| `ollama` | Free, local | Default. Other models with tool support: `llama3.2`, `llama3.3`, `qwen2.5` |
| `groq` | Free tier | Llama 70B in the cloud; needs `AI_API_KEY` |
| `anthropic` | Paid | Claude; needs `AI_API_KEY` |
| `none` | — | AI off |

More in [docs/AI.md](docs/AI.md).

## Documentation

| Document | Contents |
|---|---|
| [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) | Layers, Action pattern, events and listeners, new-feature checklist |
| [docs/AI.md](docs/AI.md) | LangChainGo, the agents, the tools and how to add an agent or a tool |
| [docs/GUIDE.md](docs/GUIDE.md) | Full tour: routes, screens, notifications, database |
| [docs/DEPLOY.md](docs/DEPLOY.md) | How to go to production |
| [AGENTS.md](AGENTS.md) | Rules for coding agents (Claude Code, etc.) |

## License

[MIT](LICENSE.md)
