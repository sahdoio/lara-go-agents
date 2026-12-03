# Laravel for Go Application

This is a full-stack Laravel for Go application with an Inertia + React + TypeScript + Tailwind frontend.

## Project Layout

- `bootstrap/app.go` — Application options (`bootstrap.Options()`), routes, middleware, database drivers, migrations, seeders, commands, schedule, listeners, jobs, and services.
- `routes/` — Route definitions (`web.go`, `api.go`, `channels.go`).
- `handlers/` — Request handler packages organized by resource.
- `actions/` — Use cases: every business rule and every database write, grouped by domain file, including the ones AI agents call.
- `ai/` — Everything AI. `ai/` itself holds the shared loop (`ai.Run`) and `Tool` helpers; each agent or AI feature lives in its own subpackage (`ai/taskassistant/`, `ai/welcome/`) with its prompt and tools.
- `docs/` — Project guides: `ARCHITECTURE.md` (layers and patterns), `GUIDE.md`, `AI.md`, `DEPLOY.md`.
- `models/` — Database models (and `CurrentUser`).
- `services/` — Application services built in `services.New` and accessed via `services.From(ctx)`.
- `commands/` — Console commands and scheduled tasks.
- `jobs/` — Queued jobs.
- `events/` & `listeners/` — Application events and listeners.
- `database/` — Migrations, seeders, and factories.
- `resources/js/pages/` — Inertia React page components.
- `tests/feature/` — Feature and direct component tests using `tests.New(t)`.

## Commands

- Run tests: `go test ./...` (filter by name, e.g. `go test ./tests/feature -run Posts`)
- Run app commands: `laravel <command>` (e.g. `laravel route:list`, `laravel list`, `laravel migrate`), or `go run . <command>` if the `laravel` CLI is not installed
- Vet Go: `go vet ./...`
- Format Go: `gofmt -w .`
- Typecheck frontend: `npm run types:check`
- Lint/format frontend: `npm run check` / `npm run check:fix`
- Build frontend assets: `npm run build` (or `npm run build:ssr` for SSR)

## Conventions

- Check the installed framework docs first. Never guess Laravel for Go APIs from Laravel PHP or other Go frameworks—use the `writing-laravel-go-apps` skill to locate and read the exact Markdown docs for the installed `go.laravel.com` version.
- Check sibling files before adding new code and match the application's existing patterns. Be disciplined about creating new folders—organize cleanly by domain, keep a model's authorization policy alongside the model (or in `policies/` if the project uses one), and group small sets of events or listeners together rather than splitting every type into its own file.
- Keep handlers lean and resource-oriented, using standard CRUD actions (`Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, `Destroy`). When an operation doesn't fit those verbs, create a focused sub-resource handler package rather than adding custom verb functions to an existing resource.
- Write expressive, direct, idiomatic Go. Favor clear domain names, short cohesive functions, and shallow structure over layers of indirection (no speculative repositories or abstract wrappers). Use comments sparingly—only for a non-obvious *why*, never to narrate what the code does.
- Keep tests straightforward and focused on app behavior. Write HTTP feature tests (`client.Get`, `client.Post`, etc.) with subsystem fakes (`queuetest.New`, `mailtest.New`, etc.), and test jobs, listeners, and scheduled logic directly in their own test files. Verify changes with real tests rather than throwaway scripts, and do not test framework behavior itself.

## Architecture rules

This project uses the Action pattern in layers, with events and listeners for side effects. Full reference: `docs/ARCHITECTURE.md`. These rules override the framework skill where it is looser (the skill only extracts actions when reused; here every write and business rule is an action).

- Every business rule and every database write (`model.Create`, `model.Update`, `model.Delete`, …) lives in `actions/`. Seeders, factories, and tests are the only exceptions.
- Entry points are thin adapters that take input, call an action, and return output: handlers (validate, authorize, call action, respond), commands, jobs (`Handle`/`Failed` call an action), listeners, and AI agents with their tools in `ai/<agent>/`.
- Handlers may run a plain read query only to display data; a read with business meaning (filters like "overdue", permissions) becomes an action, e.g. `actions.ListTasks`.
- Actions take `context.Context` first, never `*web.Request`, and return data and `error`, never HTTP responses. Prefix names that could collide in the flat package with their domain.
- Side effects belonging to another concern (emails, notifications, external APIs, AI) don't go inside the action that causes them: react with a listener on the model event (`model.Created[T]`, `model.Updated[T]` with `e.Changed(...)`, `model.Deleted[T]`) or an event in `events/`, registered in `listeners.All`. Slow or external work goes through a job (`laravel.ListenQueued`).
- Listeners are one or a few lines: filter the event, then call an action or return a job.
- AI agents live in `ai/<agent>/` (one package per agent: prompt, tools, entry function) and never write to the database directly: their tools call actions. Shared AI code (loop, `Tool`, schema helpers) stays in `ai/`. Tool results are stored with the reply (`messages.tool_results`) and rendered by the chat, so every new tool gets a view in `resources/js/components/assistant/ToolResults.tsx` (otherwise a generic field list is shown). `actions` must not import an agent that uses tools, since its tools import `actions`.
- Model hooks (`Creating`, `Updating`, `Deleting`) are only for the record's own consistency inside the transaction, never for side effects.

## Skills

Load the relevant skill under `.agents/skills/` when working on these areas:

- `writing-laravel-go-apps` — Locating version-matched framework docs, application structure, resource handlers, action functions, and Go style.
- `database-and-models` — Models, queries, relationships, forward-only migrations, schema builder, and factories.
- `validation-and-input` — Typed request bodies (`r.Validate`), query structs (`r.Query`), `validation.For` rules, and custom rules.
- `auth-and-authorization` — Session/request authentication, `models.CurrentUser`, `auth.Ability` policies, and permission checks.
- `queues-and-workflows` — Queued jobs, durable workflows, events, listeners, and scheduled tasks.
- `testing-laravel-go-apps` — Writing feature tests, database/factory/seeder setup, faking subsystems, and testing jobs and scheduled code directly.
- `inertia-frontend` — Building Inertia v3 + React + TypeScript pages, forms, shared props, and Vite Plus assets.
