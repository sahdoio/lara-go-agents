# Architecture and patterns

This project follows the **Action pattern** in a layered architecture, with **events and listeners** for reactions and side effects. This document is the reference; the short rules for coding agents are in `AGENTS.md` (section *Architecture rules*).

## The main rule

> **Every business rule and every database write lives in `actions/`.**
> Handlers, commands, jobs, listeners and agent tools only **take the input, call an action and return the output**.

That way the same rule applies wherever the call comes from: page, API, terminal, queue, event or AI agent. There are never two versions of "create task".

## Layers

Dependencies point in one direction only: **entry points → actions → models / mails / services**.

```
┌──────────────────────────── Entry points (adapters) ──────────────────────────────┐
│ handlers/   HTTP: validate, authorize, call action, respond                       │
│ commands/   terminal and schedules: read arguments, call action, print            │
│ jobs/       queue: retries/timeout, call action                                   │
│ listeners/  events: one line, turn the event into an action or job                │
│ ai/<agent>/ AI agents: prompt + tools that validate JSON and call actions         │
└───────────────────────────────────────┬───────────────────────────────────────────┘
                                        ▼
┌───────────────────────────── actions/ (use cases) ────────────────────────────────┐
│ CreateUser, CreateTask, AssignTask, RecordNotification, AddMessage…               │
│ Business rules, writes, transactions, decisions                                   │
└───────────────────────────────────────┬───────────────────────────────────────────┘
                                        ▼
┌──────────────────────────────── Domain and infrastructure ────────────────────────┐
│ models/     structs, value types (TaskStatus…), relationships, policies           │
│ mails/      emails                                                                │
│ services/   external clients (LLM, etc.), read from .env in services.New          │
│ support/    infrastructure (SMTP transport…)                                      │
└───────────────────────────────────────────────────────────────────────────────────┘
```

| Layer | May | May not |
|---|---|---|
| `handlers/` | Validate (`r.Validate`), authorize (`auth.Authorize`), read data to display, call an action, render/redirect | Create/update/delete records, decide business rules, call external APIs |
| `commands/` | Read arguments/flags, call an action, print the result | Business logic, direct writes |
| `jobs/` | Configure retries/timeout/`ShouldQueue`, call an action in `Handle` and `Failed` | Business logic |
| `listeners/` | Filter whether the event matters (`e.Changed("assignee_id")`), call an action or return a job | Business logic, more than a few lines |
| `ai/` | Prompt, tools (JSON schema, validation, calling actions), orchestrate the conversation with the LLM | Business logic, direct writes |
| `actions/` | Everything that is a rule: write, decide, orchestrate, call services | Know about HTTP (`*web.Request`, status, redirect), the terminal or the queue |
| `models/` | Fields, types, relationships, policies, consistency hooks for the record itself | Call actions, send email, call external APIs |

### Reads in handlers

A simple query **only to display data** (listing paginated users, counting records on the dashboard) may stay in the handler: turning it into an action would be a layer with no benefit. When the read carries a rule (business filters, "overdue tasks", permissions), it becomes an action. Example: `actions.ListTasks`, used by the tasks page and by the `list_tasks` tool.

## Actions

Plain functions in the single `actions` package, grouped by domain in one file (`actions/users.go`, `actions/tasks.go`, `actions/notifications.go`, `actions/conversations.go`).

```go
// actions/tasks.go
func AssignTask(ctx context.Context, task *models.Task, assigneeID int64) error {
    return model.Update(ctx, task, db.Values{"assignee_id": assigneeID})
}
```

Rules:

1. **`context.Context` first**, never `*web.Request`. From a handler, pass `r` (it implements `context.Context`). That way the action runs the same in a handler, job, command, listener or test.
2. **Plain function**, no empty struct or interface. Input with many fields uses an input struct (`actions.NewTask`).
3. **The name is the use case**: verb + noun (`CreateTask`, `DeliverNotification`, `AddMessage`).
4. **Returns data and `error`**. No HTTP responses, statuses or redirects.
5. **Format validation stays at the entry point** (`Rules()` on the form or the tool input). The action enforces the **business rules** (e.g. "already sent is not resent").
6. **Side effects belonging to another concern stay out of the action**: they go in a listener (see below). `CreateTask` doesn't send email; the `model.Created[Task]` listener does.
7. Current time via `date.Now(ctx)` / `date.Today(ctx)`, never `time.Now()`.
8. Names that could collide in the single package are prefixed with their domain.

## Events and listeners

We use events for **reactions**: "when X happens, do Y". Whatever causes X doesn't need to know about Y.

The framework fires model events on its own; they work like Eloquent *observers*:

| Event | When |
|---|---|
| `model.Created[T]` | after insert |
| `model.Updated[T]` | after update; `e.Changed("column")` tells whether the column changed |
| `model.Deleted[T]` | after delete |

A real example, the welcome email chain:

```
actions.CreateUser
  └─ model.Created[User]          → listeners.SendWelcomeNotification → actions.RecordNotification
       └─ model.Created[Notification] → listeners.QueueNotificationDelivery → jobs.SendNotification (queue)
            └─ Handle → actions.DeliverNotification
```

Rules:

- **A listener is one or a few lines**: it filters and calls an action (`laravel.Listen`) or returns a job (`laravel.ListenQueued`).
- **Slow or external work goes to the queue** (email, APIs, AI): the listener returns a job and the job calls the action.
- Register every listener in `listeners/listeners.go` (`listeners.All`).
- Group listeners by domain (`listeners/tasks.go`), not one file per listener.
- For logic that must run **before** and **inside the transaction** (e.g. generating a slug, preventing a change), use the model's own hooks (`Creating`, `Updating`, `Deleting`). Use them only for the record's own consistency, never for side effects.
- A domain event that isn't a model event (e.g. "order approved"): create a struct in `events/` and dispatch it from the action.

## AI agents

Everything AI lives in `ai/`, **one package per agent**. `actions/` holds only the business rules, including the ones the agents use.

```
ai/
  agent.go             ai.Run: the LLM ↔ tools loop, shared by all agents
  tool.go              ai.Tool, ai.NewTool, Schema/Prop/Enum
  taskassistant/       the task chat agent
    taskassistant.go   StartConversation, Send: store messages via actions and run the loop
    prompt.go          the system prompt
    tools.go           the tools: validate arguments and call actions
  welcome/             the welcome email writer (a single call, no tools)
    welcome.go
```

Rules:

- **An agent is an entry point**, like a handler: no business rules and no direct writes. If a tool needs to change something, it calls an action (`actions.CreateTask`). If the action doesn't exist, create it in `actions/`.
- **Each agent has its own folder** with its prompt, tools and entry function. What serves all of them (loop, `Tool`, schema helpers) stays in `ai/`.
- **Import direction**: `ai/<agent>` → `actions` → `models`. `actions` may only import an agent that does **not** use tools (like `ai/welcome`, called by `actions/notifications.go`); importing an agent with tools would create a cycle, because the tools import `actions`.
- **New agent**: create `ai/<name>/` with `prompt.go`, `tools.go` (if it uses tools) and the entry function that calls `ai.Run`. Call it from a handler, job or listener.

Details in [AI.md](AI.md).

## Checklist for a new feature

1. **Model and migration** in `models/` and `database/migrations/` (if there is new data).
2. **Action** in `actions/<domain>.go` with the rule.
3. **Entry point(s)** calling the action: handler (+ route + page), command, an agent tool in `ai/<agent>/tools.go`…
4. **Reactions** (email, notification, integration): a listener in `listeners/<domain>.go`, registered in `listeners.All`; if it's slow, a job in `jobs/`.
5. **Tests** in `tests/feature/`: through the entry point (HTTP), and the action or job directly when it makes sense.

## Quick review (code review)

- Is there a `model.Create` / `model.Update` / `model.Delete` outside `actions/` (and seeders/factories/tests)? → move it to an action.
- Is there a business-rule `if` in a handler, command, job, listener or agent/tool? → move it to the action.
- Does an action take `*web.Request` or return `*web.Response`? → switch to `context.Context` and data.
- Does an action send email or call an API belonging to another concern? → event + listener (+ job).
- Is a listener more than one filter and one call? → the logic goes into an action.
