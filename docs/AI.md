# AI in the project: LangChainGo and the task agent

A guide to how AI fits into this application: what LangChainGo is, what it does here, how the **Assistant** agent works, and which files to look at.

## Summary

- **LangChainGo is a library** (a Go dependency), not a module or a separate service: `github.com/tmc/langchaingo v0.1.15` in `go.mod`. Nothing runs on the side: it is compiled into the binary.
- The project uses **only the `llms` package** from the library: the `llms.Model` interface and the providers `llms/openai` (for Ollama and Groq, which mimic the OpenAI API) and `llms/anthropic` (Claude).
- **Default model: Llama 3.1 running locally on Ollama**: free, no key, and it supports tools (required by the agent).
- **The agent loop is ours**, hand-written in `ai/agent.go`. We don't use LangChainGo's `agents`, `chains` or `memory`. This keeps the code short, explicit and testable.
- **Agents live in `ai/`**, one package per agent. The business rules they use live in `actions/`: tools only call actions (see [ARCHITECTURE.md](ARCHITECTURE.md)).
- AI shows up in **two places**:
  1. **Welcome email text**: a simple call (one prompt, one response).
  2. **Assistant**: an agent with tools that reads and changes projects and tasks.
- **Without an LLM everything keeps working** (`AI_PROVIDER=none` or Ollama off): the email uses a fixed text and the chat replies that the assistant isn't configured or that it couldn't reach the model.

## Where to look

| File | What it has |
|---|---|
| `go.mod` | The `github.com/tmc/langchaingo` dependency |
| `services/services.go` | Picks the provider from `AI_PROVIDER`, creates the client from `.env` and stores it in `Services.LLM` |
| `bootstrap/app.go` | Registers the services in the app: `Services: laravel.BuildServices(services.New)` |
| `ai/agent.go` | `ai.Run`: the LLM ↔ tools loop, shared by all agents |
| `ai/tool.go` | `ai.Tool`, `ai.NewTool` (validates the arguments) and the `Schema`, `Prop`, `Enum` helpers |
| `ai/taskassistant/taskassistant.go` | `StartConversation` / `Send`: saves the message, runs the agent and saves the reply |
| `ai/taskassistant/prompt.go` | The task assistant's system prompt |
| `ai/taskassistant/tools.go` | The assistant's tools: they validate the arguments and call actions |
| `ai/welcome/welcome.go` | `welcome.Write`: the welcome email text (one prompt, one response) |
| `actions/conversations.go` | The chat writes: `CreateConversation`, `AddMessage`, `ConversationMessages` |
| `actions/notifications.go` | Calls `welcome.Write` when delivering the welcome notification |
| `models/conversation.go` | `Conversation` and `Message` (chat history, with the tools used in each reply) |
| `database/migrations/2026_12_02_230409_create_conversations_table.go` | `conversations` and `messages` tables |
| `handlers/conversations/`, `handlers/conversationmessages/` | HTTP: open a conversation, list and send messages |
| `routes/web.go` | `conversations` and `conversations/{conversation}/messages` routes |
| `resources/js/pages/Conversations/Index.tsx` | Chat screen (React) |
| `tests/feature/assistant_test.go` | Agent tests with a "scripted" LLM, without calling the API |
| `tests/feature/notifications_test.go` | Welcome email tests with `fake.NewFakeLLM` |

## Configuration

### Default option: local Llama with Ollama (free, no key)

```bash
brew install ollama          # or download from https://ollama.com
ollama serve                 # keeps the server running at http://localhost:11434 (the Mac app already does this)
ollama pull llama3.1         # downloads the model (~4.9 GB, only once)
```

In `.env`:

```env
AI_PROVIDER=ollama
AI_MODEL=llama3.1            # optional; this is the default
```

**Why `llama3.1`?** The agent needs a model that supports **tools** (tool calling). In the Ollama catalog, models tagged *tools* support it; `llama3.1` (8B) is the free Llama with tools that runs well on a laptop (~8 GB of free RAM). Free alternatives with tools on Ollama:

| Model | Size | When to use |
|---|---|---|
| `llama3.1` (default) | 8B, ~4.9 GB | Good balance |
| `llama3.2` | 3B, ~2 GB | Weaker machine; makes more tool mistakes |
| `llama3.3` | 70B, ~43 GB | Much better, but needs a lot of RAM/GPU |
| `qwen2.5` | 7B, ~4.7 GB | Not Llama, but usually gets tools right more often |

To switch: `ollama pull <model>` and `AI_MODEL=<model>` in `.env`.

> **Technical detail:** LangChainGo's `llms/ollama` package (v0.1.15) **doesn't send tools**. That's why the project talks to Ollama through its OpenAI-compatible API (`http://localhost:11434/v1`) using `llms/openai`, which does. `AI_BASE_URL` changes that address (e.g. Ollama on another machine).

### Other options

| `AI_PROVIDER` | Cost | `.env` |
|---|---|---|
| `groq` | Llama in the cloud, free tier with limits | `AI_API_KEY=<key from https://console.groq.com>`; default model `llama-3.3-70b-versatile` |
| `anthropic` | Paid | `AI_API_KEY=sk-ant-...`; default model `claude-opus-5-5` |
| `none` | — | AI off; everything uses the fixed texts |

`services.New` reads these variables once, when the app boots. Any code accesses the client with:

```go
llm := services.From(ctx).LLM   // llms.Model, or nil if AI is off
```

`LLM` is the `llms.Model` interface, not a concrete client. So switching providers changes nothing in `actions/` or `ai/`, and tests can swap it for a fake.

## Use 1: simple call (welcome email)

`ai/welcome/welcome.go`:

```go
message, err := llms.GenerateFromSinglePrompt(ctx, llm, welcomePrompt(user),
    llms.WithMaxTokens(4000),
    llms.WithThinkingEffort(llms.ThinkingEffortLow),
)
```

- Sends a prompt and gets text back. No history and no tools.
- On error (or with no key), it uses `defaultWelcomeMessage` and logs a warning: **AI never blocks the email**.
- The text is saved in `notifications.body` before sending, so retries resend the same text.

This is the pattern to copy for any "generate a text" (summary, title suggestion, etc.): a function in an action, with a fallback.

## Use 2: the agent (Assistant)

### What an "agent" is here

An agent is an LLM that, instead of only replying with text, can **ask to run functions** (tools) and decide the next step based on the result. The cycle:

```
user: "Create the task Review deploy in Infra for Grace, due Friday"
   ▼
LLM ──► asks for list_projects            ──► app runs it, returns JSON
LLM ──► asks for list_users {search:Grace} ──► app runs it, returns JSON
LLM ──► asks for create_task {...}         ──► app runs actions.CreateTask
LLM ──► replies with text: "I created task #12 ..."   (end of loop)
```

The model never touches the database. It only **asks**, and our code does the work, going through the same actions and validations the screens use.

### Flow of a message

```
POST /conversations/{id}/messages
  └─ handlers/conversationmessages.Store
       └─ taskassistant.Send                      (ai/taskassistant/taskassistant.go)
            ├─ actions.AddMessage(role: user)
            ├─ actions.ConversationMessages: the whole history
            ├─ ai.Run(ctx, llm, systemPrompt, history, Tools())   (ai/agent.go)
            │    ├─ builds: system prompt + history + tool definitions
            │    └─ loop (max. 10 rounds):
            │         llm.GenerateContent(...)
            │         ├─ no tool calls → final text, exit
            │         └─ tool calls → runTool for each one,
            │                         append results and repeat
            └─ actions.AddMessage(role: assistant, content, tools: [names used])
```

Key points of `ai/agent.go` and the assistant:

- **`maxSteps = 10`**: a safety limit against infinite loops.
- **`runTool` always returns JSON** to the model, even on error (`{"error": "not found"}`), so it can correct itself instead of the request failing.
- **System prompt** (`ai/taskassistant/prompt.go`): passes today's date (so "Friday" becomes a date) and who the user is (so "me" works), tells the model to look up IDs instead of making them up, to ask for clarification when something is ambiguous, and to reply in the user's language.
- **Refusal** (`StopReason == "refusal"`): replies with a fixed message.

### The tools (`ai/taskassistant/tools.go`)

| Tool | Does | Calls |
|---|---|---|
| `list_projects` | Lists projects | direct query |
| `create_project` | Creates a project | `CreateProject` |
| `list_users` | Searches people by name/email | direct query |
| `list_tasks` | Filters by project, assignee, status, overdue | `actions.ListTasks` |
| `create_task` | Creates a task (emails the assignee) | `actions.CreateTask` |
| `update_task_status` | Changes status | `actions.UpdateTaskStatus` |
| `assign_task` | Assigns/reassigns (sends an email) | `actions.AssignTask` |

Each tool has:

1. **Definition** (`llms.Tool`): name, description and JSON Schema of the arguments. This is what the model sees, so **the description works as a prompt**: say when to use it and where the IDs come from.
2. **Input struct** with `json` tags and, if needed, `Rules()` with the framework's validation rules (`rule.Required`, `model.Exists[...]`, etc.).
3. **Function** `func(ctx, in) (any, error)` that calls an action.

The generic helper `ai.NewTool[In]` does the rest: it decodes the model's JSON into `In`, validates it and, if it's invalid, returns `{"validation_errors": ...}` to the model (not an error: the model reads it and tries again).

Emails and other side effects **are not in the tools**. `create_task` only calls `actions.CreateTask`; the email goes out because the `model.Created[Task]` listener reacts (see "Notifications" in [GUIDE.md](GUIDE.md)). So creating from the screen or through the agent gives the same result.

### How replies show up on screen

Each tool's result is saved with the reply (the `messages.tool_results` column), and the chat screen shows **the real data** in its own component, right below the model's text. The model writes only one or two sentences; the prompt forbids repeating data, writing JSON or making up results.

| Tool | How it shows up |
|---|---|
| `list_tasks` | Task table (status, assignee, due date, overdue in red) |
| `create_task`, `update_task_status`, `assign_task` | Task card |
| `list_projects` / `list_users` | List; collapsed under "Looked up…" when it was only a lookup to find IDs |
| `create_project` | Project card |
| Tool without its own view | Generic field list |
| Error or `validation_errors` | Warning line: "⚠ create_task failed: …" |

The components live in `resources/js/components/assistant/ToolResults.tsx`, in the `views` map. **New tool = one entry in that map** (without one, it falls back to the generic list).

### Robustness with small models (Llama 8B)

Llama 3.1 8B makes more mistakes than large models. The code compensates:

- **Names instead of IDs**: Llama makes up IDs instead of looking them up. So the tools take `project`, `assignee` and `task` **by name or title** ("Website", "Grace", "Rotate keys"), and `.WithLookup(field, search)` converts them to the ID. An exact name beats a partial one; if there are several, the model gets the list and asks the user. `"me"` (or "eu", "mim", "minhas"…) becomes the current user. IDs are still accepted.
- **"all"/"any"/empty in an optional filter**: the filter is ignored.
- **Numbers as text** (`"task": "3"`): `ai.NewTool` converts them to the field's type before validating.
- **Wrong type**: becomes `validation_errors` with a clear message, and the model tries again.
- **Parameter descriptions matter**: the small model fills in every field. Each filter's description says when to leave it empty.
- **Saved arguments**: each item in `messages.tool_results` stores `name`, `arguments` and `result`, so you can see in the database exactly what the model asked for.
- **Several tools at once**: each result goes in a separate message, because LangChainGo's OpenAI client requires it.
- **Dates**: the prompt includes the dates of the next 7 days already computed, so "Friday" becomes the right date.

### Adding a tool

Example: a `delete_task` tool.

```go
// 1. input + validation
type deleteTaskInput struct {
    TaskID int64 `json:"task"`
}

func (in *deleteTaskInput) Rules() validation.Rules {
    return validation.For(in, rule.Field(&in.TaskID, rule.Required))
}

// 2. function that calls an action
func deleteTask(ctx context.Context, in deleteTaskInput) (any, error) {
    task, err := model.Find[models.Task](ctx, in.TaskID)
    if err != nil {
        return nil, err // NotFound becomes {"error":"not found"} for the model
    }
    return map[string]bool{"deleted": true}, actions.DeleteTask(ctx, &task)
}

// 3. register in Tools()
ai.NewTool("delete_task", "Delete a task permanently. Confirm with the user before calling.",
    ai.Schema(map[string]any{
        "task": ai.Prop("string", "The task's title (or its ID)."),
    }, "task"), deleteTask).
    WithLookup("task", tasksTitled),
```

Rules of thumb:

- Give the tool a view in `ToolResults.tsx` (see above).

- The business rule lives in the **action**; the tool only adapts.
- Descriptions in English and to the point; say which tool the IDs come from.
- Return useful data (the created/changed object), not just `ok`.
- Destructive actions: ask for confirmation in the description or the system prompt.

## Adding a new agent

Each agent is a package in `ai/<name>/`. Example: an agent that summarizes a user's day.

```
ai/dailysummary/
  dailysummary.go   func Summarize(ctx, user) (string, error): builds the history and calls ai.Run
  prompt.go         the system prompt
  tools.go          func Tools() []ai.Tool: tools that call actions (e.g. actions.ListTasks)
```

```go
// ai/dailysummary/dailysummary.go
func Summarize(ctx context.Context, user models.User) (string, error) {
    ctx, span := ai.StartAgent(ctx, "dailysummary") // logs and traces
    defer span.End()

    history := []models.Message{{Role: models.RoleUser, Content: "Summarize my day."}}

    reply, err := ai.Run(ctx, services.From(ctx).LLM, systemPrompt(ctx, user), history, Tools())
    if err != nil {
        return "", err
    }

    return reply.Text, nil
}
```

The agent is called from an entry point (handler, job, command or listener). An agent without tools, like `ai/welcome`, can be called from an action. An agent with tools can't, because its tools import `actions` and that would create an import cycle.

## Observability

Every AI call produces a **log**, a **trace** and a **database record**. The code lives in `ai/telemetry.go`:

- `ai.StartAgent(ctx, "name")` opens the agent's span;
- `ai.Generate` / `ai.Complete` wrap each LLM call;
- `traceTool` wraps each tool.

The attributes follow the OpenTelemetry GenAI convention (`gen_ai.*`).

### 1. Logs (terminal)

```
INFO LLM call. agent=taskassistant model=llama3.1 duration_ms=3660 input_tokens=1116 output_tokens=25 tool_calls=1
INFO AI tool call. agent=taskassistant tool=assign_task ok=true duration_ms=16 arguments="{\"assignee\":\"me\",\"task\":\"Rotate keys\"}"
INFO LLM call. agent=taskassistant model=llama3.1 duration_ms=725 input_tokens=498 output_tokens=19 tool_calls=0
```

Failures show up as `WARN` (`LLM call failed.`, `AI tool failed.`).

### 2. Traces (Jaeger)

**What it is.** [Jaeger](https://www.jaegertracing.io) is an open-source tool that collects and shows *traces*. A trace is the timeline of one operation, such as one chat message, split into *spans*. Each span is one step: the agent run, a call to the LLM, a tool, a SQL query, a job, an email. Spans nest, so you see what called what and how long each step took.

**What it's for.** It answers questions the logs can't answer at a glance:
- Why was this reply slow? Was it the LLM, a tool, or a query?
- Which tools did the agent call, with which arguments, and in what order?
- What did a tool trigger in turn (listeners, jobs, emails)?
- Where exactly did it fail?

**How it gets the data.** The app sends traces using OpenTelemetry (OTLP) to the address in `OTEL_EXPORTER_OTLP_ENDPOINT`. Jaeger runs in Docker as `lara-go-jaeger`: it receives traces on port 4318 and serves its UI on port 16686. It keeps traces in memory, so they're gone when the container restarts. That's fine for local development.

**How to use it.**

1. Make sure it's running: `docker compose up -d` (or just `docker compose up -d lara-go-jaeger`). `.env` already has `OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318`.
2. Use the app: send a message in the Assistant.
3. Open **http://localhost:16686**.
4. Under **Service**, pick **lara-go-agents**. Optionally pick the operation `POST /conversations/{conversation}/messages`. Then click **Find Traces**.
5. Open a trace from the list. You get its timeline:

```
POST /conversations/{conversation}/messages
└─ ai.agent taskassistant                4.4s
   ├─ ai.llm llama3.1                    3.7s   tokens 1116 → 25
   ├─ ai.tool assign_task                16ms   ok
   │  ├─ SELECT tasks / UPDATE tasks …           (the action's SQL)
   │  ├─ INSERT notifications                    (event listener)
   │  └─ app/jobs.SendNotification → mail.send   (job and email)
   └─ ai.llm llama3.1                    0.7s   tokens 498 → 19
```

6. Click a span to see its attributes: `gen_ai.tool.call.arguments` and `gen_ai.tool.call.result` on tools, tokens on LLM calls. A tool or LLM call with an error shows up in red. The welcome writer shows up as `ai.agent welcome`, inside the trace of the job that sends the email.

To send the same traces to Sentry, Grafana Tempo, Honeycomb, Datadog, etc., change `OTEL_EXPORTER_OTLP_ENDPOINT` (and the headers) in `.env`. To turn it off, leave the variable empty.

### 3. Database

Each assistant reply stores its tools in `messages.tool_results`:

```bash
docker exec lara-go-db psql -U postgres -d laravel -c \
  "select m.id, m.created_at, t->>'name' as tool, t->'arguments' as args, left(t->>'result', 80) as result
   from messages m, jsonb_array_elements(m.tool_results::jsonb) t order by m.id desc limit 20;"
```

### New agent

Open the span with `ai.StartAgent(ctx, "name")` at the agent's entry point and call the LLM through `ai.Run`, `ai.Generate` or `ai.Complete`. That gives it logs and traces with nothing else to do.

## Tests without calling the API

No test calls Anthropic. Since `Services.LLM` is the `llms.Model` interface, tests swap the client:

- **Welcome email**: `fake.NewFakeLLM([]string{"..."})`, a fake that ships with LangChainGo itself (`llms/fake`).
- **Agent**: `scriptedLLM` in `tests/feature/assistant_test.go`, which returns predefined responses in order (`toolCall(...)`, then `text(...)`) and records what it received. This lets you test the whole loop: the model "asks" for `create_task`, the task is really created in the database and the final reply is saved.
- **Isolated tools**: `taskassistant.Tools()` and call `Run(ctx, argsJSON)` directly.

```bash
go test ./tests/feature/ -run Assistant
```

## Limits and possible next steps

- The reply is **synchronous**: the HTTP request waits for the agent to finish. For long replies, `taskassistant.Send` could move to a job and stream via Reverb.
- The **whole** history is sent with each message. Very long conversations increase cost and latency; old messages could be summarized or trimmed.
- Only **text messages** are saved (plus the names of the tools used); tool results aren't resent in later messages. The agent looks things up again when it needs to.
- Switching provider or model: `AI_PROVIDER` / `AI_MODEL` in `.env`; for a new provider, a `case` in `services/newLLM`.
- Small models (8B) sometimes get tool arguments wrong. Validation returns `validation_errors` and the model tries again, but complex requests work better with larger models (Groq `llama-3.3-70b-versatile`).
