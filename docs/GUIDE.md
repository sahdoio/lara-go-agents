# Project Guide

A walkthrough of what this application contains, how the pieces fit together, and what you can see and use today.

## What this is

A **Laravel for Go** application (framework `go.laravel.com` v0.1.0). It is the Go counterpart of a Laravel PHP project: same ideas (routes, handlers, middleware, models, migrations, queues, a CLI like `artisan`), written in Go and compiled into one binary. It mirrors the sibling `lara-rust-app` feature for feature.

It is a **full-stack app**:

| Layer | Technology | Lives in |
|---|---|---|
| Backend / HTTP server | Go + Laravel for Go | `bootstrap/`, `routes/`, `handlers/`, `models/`, … |
| Screens (UI) | React + TypeScript + Tailwind, via **Inertia** | `resources/js/` |
| Database | PostgreSQL 17 (Docker container `lara-go-db`, port **5433**) | `database/` |
| Cache / queues (optional) | Redis 7 (Docker container `lara-go-redis`, port **6382**) | — |
| Email (local) | Mailpit (Docker container `lara-go-mailpit`, SMTP **1025**, inbox at http://localhost:8025) | — |

> The app is called **Taskpilot** (`APP_NAME` in `.env`). It has **login/logout, a dashboard, users and projects CRUDs, tasks, notifications, and an AI assistant chat**, all behind authentication.

## Tech stack

### Backend (Go)

| Tech | Version | What it does here |
|---|---|---|
| **Go** | 1.27 | The language the server is written in. Compiles to one native binary |
| **Laravel for Go** (`go.laravel.com`) | 0.1.0 | The framework: routing, handlers, middleware, models, migrations, sessions, queues, scheduler, CLI |
| pgx | 5.x | PostgreSQL driver underneath models and queries |
| go-redis | 9.x | Redis client (configured, not used yet) |
| OpenTelemetry | 1.x | Optional tracing (`OTEL_*` in `.env`) |

### Frontend (TypeScript)

| Tech | Version | What it does here |
|---|---|---|
| **React** | 19 | The UI components (`resources/js/pages/*.tsx`) |
| **TypeScript** | 5.9 | Typed JavaScript; checked with `npm run types:check` |
| **Inertia.js** | 3.x | Glue between the Go handlers and the React pages. Replaces a REST API + client-side router |
| **Tailwind CSS** | 4.x | Utility-class styling (`resources/css/app.css`) |
| **Vite+** (`vite-plus`, CLI `vp`) | 1.8 | Dev server, production bundler, linter, and formatter |

### Infrastructure and tooling

| Tech | Used for |
|---|---|
| **PostgreSQL 17** | Users, sessions, cache, queue jobs (`compose.yaml`) |
| **Redis 7** | Running, but not used yet; ready for cache/sessions/queues |
| Docker Compose | Runs Postgres and Redis locally, on ports that don't clash with `lara-rust-app` |
| nodemon + concurrently | `npm run dev`: restarts the Go server on change and runs server, queue, and Vite together |

## How the UI works (Inertia)

1. The browser requests a URL, e.g. `GET /users`.
2. A Go handler answers with a *page name* and its *props*:
   ```go
   // handlers/users/users.go
   return inertia.Render("Users/Index", inertia.Props{"users": users})
   ```
3. Inertia loads `resources/js/pages/Users/Index.tsx` and passes it the props.
4. Later clicks swap pages without a full reload, fetching the next page's props as JSON.

So **every screen = one Go handler + one React file in `resources/js/pages/`**.

Props shared with *every* page come from `share` in `bootstrap/app.go`:

| Shared prop | Value |
|---|---|
| `name` | `APP_NAME` from `.env` |
| `auth.user` | the logged-in user (`id`, `name`, `email`, …; never the password), or `null` for guests |
| `status` | a one-time `status` message stored in the session, if any |

One-time messages after a save ("User created.") travel in the page's `flash.toast` field, set with `inertia.Flash` in the handler and shown by the layout.

## Routes

Output of `laravel route:list` (or `go run . route:list`):

| Method | URL | What it returns | Handler |
|---|---|---|---|
| `GET` | `/` | Redirects to `/login` (a signed-in user then lands on `/dashboard`) | `route.Redirect` |
| `GET` | `/login` | **Login screen** (guests only), route name `login` | `sessions.Create` |
| `POST` | `/login` | Checks email + password, signs in, redirects to `/dashboard` (max 5 failed tries per minute) | `sessions.Store` |
| `POST` | `/logout` | Signs out, redirects to `/login` | `sessions.Destroy` |
| `GET` | `/dashboard` | **Dashboard**, route name `dashboard` | `dashboard.Show` |
| `GET` | `/users` | **Users list** (10 per page) | `users.Index` |
| `GET` | `/users/create` | **New user form** | `users.Create` |
| `POST` | `/users` | Creates a user | `users.Store` |
| `GET` | `/users/{user}/edit` | **Edit user form** | `users.Edit` |
| `PUT/PATCH` | `/users/{user}` | Updates a user | `users.Update` |
| `DELETE` | `/users/{user}` | Deletes a user (not yourself) | `users.Destroy` |
| `GET` | `/notifications` | **Notifications list**, read-only (15 per page, `?status=pending\|sent\|failed`) | `notifications.Index` |
| `GET` | `/projects` | **Projects list** with task counts (15 per page) | `projects.Index` |
| `GET` | `/projects/create` | **New project form** | `projects.Create` |
| `POST` | `/projects` | Creates a project | `projects.Store` |
| `GET` | `/projects/{project}/edit` | **Edit project form** | `projects.Edit` |
| `PUT/PATCH` | `/projects/{project}` | Updates a project | `projects.Update` |
| `DELETE` | `/projects/{project}` | Deletes a project and its tasks | `projects.Destroy` |
| `GET` | `/tasks` | **Tasks list**, read-only (`?project_id=…&status=todo\|in_progress\|done`) | `tasks.Index` |
| `GET` | `/conversations` | **Assistant chat**, empty (new chat) | `conversations.Index` |
| `POST` | `/conversations` | Starts a conversation with the first message, runs the agent | `conversations.Store` |
| `GET` | `/conversations/{conversation}` | **Assistant chat** with that conversation (only its owner; others get 404) | `conversations.Show` |
| `POST` | `/conversations/{conversation}/messages` | Sends another message, runs the agent | `conversationmessages.Store` |
| `GET` | `/api/version` | JSON: `{ "laravel": "0.1.0" }` | `routes/api.go` |
| `GET` | `/up` | Health check | `bootstrap/app.go` (`Health: "/up"`) |
| any | anything else | **404 Error screen** | `route.Fallback(...)` in `routes/web.go` |

`routes/web.go` redirects `/` to `/login` and has two groups: `auth.RedirectIfAuthenticated` (`/login`; a signed-in user goes to `/dashboard`), and `auth.Authenticate` (`/logout`, `/dashboard`, `/users…`, `/projects…`, `/notifications`, `/tasks`, `/conversations…`; a guest goes to `/login`, then back to the page they wanted).

`routes/api.go` holds JSON endpoints, automatically prefixed with `/api`, with no session.

## Screens

| Screen | URL | File |
|---|---|---|
| Error | any unknown URL | `resources/js/pages/Error.tsx` |
| Login | `/login` (also the home page) | `resources/js/pages/auth/Login.tsx`: split screen, the form on the left and a decorative panel with charts on the right (hidden on small screens) |
| Dashboard | `/dashboard` | `resources/js/pages/Dashboard.tsx`: greeting banner, stat cards (users, open tasks, overdue, failed notifications), task progress by status, your open tasks with due badges, recent assistant chats, recent notifications, newest users. Data from `handlers/dashboard`, using `actions.SummarizeTasks` and `actions.ListOpenTasksFor` |
| Users | `/users` | `resources/js/pages/Users/Index.tsx`: table, Edit/Delete, pagination |
| Projects | `/projects` | `resources/js/pages/Projects/Index.tsx`: name, description, task count (links to the filtered Tasks list), Edit/Delete |
| New user | `/users/create` | `resources/js/pages/Users/Create.tsx` |
| Edit user | `/users/{id}/edit` | `resources/js/pages/Users/Edit.tsx`: leave the password blank to keep it |
| Notifications | `/notifications` | `resources/js/pages/Notifications/Index.tsx`: read-only table (user, type, channel, status badge with the error if it failed, created/sent times), tabs All / Pending / Sent / Failed, pagination |

| Tasks | `/tasks` | `resources/js/pages/Tasks/Index.tsx`: read-only table (project, assignee, status, due date in red when overdue), project and status tabs |
| Assistant | `/conversations` | `resources/js/pages/Conversations/Index.tsx`: chat. Past conversations on the left, suggestion cards on an empty chat, message bubbles with the tool results as tables and cards (`components/assistant/ToolResults.tsx`), a typing indicator while the agent works, an auto-growing composer (Enter sends, Shift+Enter adds a line) |

Signed-in screens share `resources/js/layouts/AppLayout.tsx` (logo and app name, sidebar menu: Dashboard, Users, Projects, Tasks, Assistant, Notifications; a **View on GitHub** button; current user, **Log out**, header, success message). The icon is `public/favicon.svg`, with `public/favicon.ico` and `public/apple-touch-icon.png` exported from it for older browsers and iOS; `resources/views/app.html` links all three. Shared pieces live in `resources/js/components/` (`UserForm`, `Pagination`), types in `resources/js/types/index.ts`.

Rules enforced on the server (`handlers/users/users.go`):

- Name required (max 255). Email required, valid, unique, and saved in lowercase.
- Password at least 8 characters (`rule.Password`) and must match the confirmation. On edit it's optional.
- You can't delete your own account (`models.DeleteUser` policy in `models/user.go`); the Delete button is hidden on your own row, and the server answers `403` if tried anyway.

## Users and login

- **Login:** at `/login`, via the `auth.Session[models.User]` middleware in `bootstrap/app.go`. There's no sign-up screen: accounts are created by a signed-in user on **Users → New user**.
- **Seeding:** `laravel db:seed` (or `go run . db:seed`) runs `database/seeders/seeders.go` and creates:

  | Name | Email | Password |
  |---|---|---|
  | Test User | `test@example.com` | `password` |

  Plus two projects (Website, Infra) with a few tasks, some overdue (`database/seeders/tasks.go`).

  The email is unique, so seeding twice fails. To run only one seeder: `laravel db:seed tasks`. To start over: `laravel migrate:fresh --seed`.

## Notifications and the welcome email (events + listeners)

Every new user gets a row in the `notifications` table and a welcome email. It's built with events and listeners, Laravel's version of the **observer pattern**: the code that creates a user doesn't know what happens next; listeners subscribe to the event and react.

### Layers

Dependencies point one way: entry points → actions → models/mails.

| Layer | Package | Role in this feature |
|---|---|---|
| Entry points (HTTP) | `handlers/users` | Validate the form, authorize, call an action, respond. No business logic |
| Entry points (events) | `listeners/` | One line each: turn an event into an action or a job |
| Entry points (queue) | `jobs/` | `SendNotification`: retries, then calls an action |
| **Use cases** | `actions/` | `CreateUser`, `UpdateUser`, `DeleteUser` (`actions/users.go`); `RecordNotification`, `DeliverNotification`, `MarkNotificationFailed` (`actions/notifications.go`) |
| Domain | `models/` | `User`, `Notification`, and the typed values `NotificationType`, `NotificationChannel`, `NotificationStatus` |
| Emails | `mails/` | `Welcome`, and `ForNotification` (which email each notification type sends) |
| Infrastructure | `support/mailer` | `SMTP` transport, registered as the `smtp` mailer in `bootstrap/app.go` |

Actions take a `context.Context`, not a request, so the same use case runs from a handler, a listener, a job, or a command.

### Flow

```
handlers/users.Store ──► actions.CreateUser               (hash password, insert)
   │  framework dispatches model.Created[models.User]
   ▼
listeners.SendWelcomeNotification ──► actions.RecordNotification
   │  inserts notifications: type=welcome, channel=mail, status=pending
   │  framework dispatches model.Created[models.Notification]
   ▼
listeners.QueueNotificationDelivery ──► queues jobs.SendNotification   (ListenQueued; only channel=mail)
   ▼  (on `queue:work`)
jobs.SendNotification.Handle ──► actions.DeliverNotification
   │  loads notification + user, mails.ForNotification picks the email, sends it
   ├─ success → status=sent, sent_at=now  (already sent? does nothing, so retries never double-send)
   └─ fails 3 times → Failed ──► actions.MarkNotificationFailed: status=failed, error=<message>
```

Why two steps? The record is written in the request, so it exists even if email is down. Sending happens on the queue, so the form doesn't wait for the mail server and failed sends are retried.

**The welcome text is written by AI** with [LangChainGo](https://github.com/tmc/langchaingo), by default with **Llama running locally on Ollama** (free). `services.New` builds `services.From(ctx).LLM` from `AI_PROVIDER` (`ollama`, `groq`, `anthropic` or `none`) and `AI_MODEL`; see [AI.md](AI.md). `welcome.Write` (`ai/welcome/`) asks for two or three sentences at low effort. The text is stored in `notifications.body` before sending, so retries resend the same text and the Notifications screen shows it. Without a provider, or if the AI call fails, a fixed text is used and a warning is logged: the email always goes out. Tests swap the LLM for `fake.NewFakeLLM`.

**Where the email goes**, chosen in `.env`:

| `MAIL_MAILER` | Result |
|---|---|
| `smtp` + `MAIL_HOST=127.0.0.1`, `MAIL_PORT=1025` (default) | Mailpit: open http://localhost:8025 |
| `smtp` + `MAIL_HOST=sandbox.smtp.mailtrap.io`, `MAIL_PORT=2525`, `MAIL_USERNAME`/`MAIL_PASSWORD` from your Mailtrap inbox | Mailtrap |
| `log` | Only written to the log |

The email is sent by the queue worker, so keep `npm run dev` running (it starts `queue:work`), or run `laravel queue:work`. Without a worker, notifications stay `pending`.

**Adding another notification** (e.g. "password changed"): add a `NotificationType` constant in `models/notification.go`, a mailable in `mails/` plus a `case` in `mails.ForNotification`, and call `actions.RecordNotification` with that type where it happens (usually a listener). Delivery, retries, and status tracking come for free. A row with a `channel` other than `mail` isn't queued (`ShouldQueue`), ready for future SMS/Slack channels.

## Tasks and the assistant (an AI agent with tools)

A small task tracker (projects and tasks) that you manage by talking to an agent in the **Assistant** screen. The agent is an LLM (Llama on Ollama by default), called through LangChainGo, with tools that run this app's own use cases.

### Domain

- `projects`: `name` (unique), `description`.
- `tasks`: `project_id`, `assignee_id` (optional user; set to null if the user is deleted), `title`, `description`, `status` (`todo`, `in_progress`, `done`), `due_on` (a date). Overdue = not done and `due_on` before today.
- Use cases in `actions/tasks.go`: `CreateProject`, `CreateTask`, `UpdateTaskStatus`, `AssignTask`, `ListTasks`, `NotifyTaskAssignee`.
- **Assigning a task emails the assignee**, through the same notification chain as the welcome email: `listeners/tasks.go` reacts to `model.Created[Task]` (if it has an assignee) and `model.Updated[Task]` (only when `assignee_id` changed) → `actions.NotifyTaskAssignee` → `RecordNotification` (type `task_assigned`) → queue → `mails.TaskAssigned`.

### The agent (`ai/`)

| File | What it holds |
|---|---|
| `ai/taskassistant/tools.go` | The tools: name, description, JSON schema, and a function that calls an action. Arguments are validated with `validation.For` rules; invalid input goes back to the model as `{"validation_errors": …}` so it can fix itself |
| `ai/agent.go` | `ai.Run`: the loop shared by every agent. Sends the system prompt + conversation + tool definitions; while the model asks for tools, runs them and sends back the results; stops at plain text (max 10 rounds) |
| `ai/taskassistant/taskassistant.go` | The chat flow: `StartConversation` / `Send` store the user message (via `actions.AddMessage`), run the agent on the whole history, store the reply and the tools it used |
| `ai/taskassistant/prompt.go` | The system prompt |
| `actions/conversations.go` | The writes the chat needs: `CreateConversation`, `AddMessage`, `ConversationMessages` |

Tools:

| Tool | Does |
|---|---|
| `list_projects` / `create_project` | Read / add projects |
| `list_users` | Find people by name or email (to get IDs for assigning) |
| `list_tasks` | Filter by project, assignee, status, or overdue |
| `create_task` | New task with optional description, due date, assignee |
| `update_task_status` | Move a task to todo / in_progress / done |
| `assign_task` | Assign or reassign (emails the assignee) |

The system prompt tells the model today's date (so "Friday" becomes a date), who the user is (so "me" works), to look IDs up instead of guessing, and to answer in the user's language.

**Turning it on:** install [Ollama](https://ollama.com), run `ollama pull llama3.1`, and keep `AI_PROVIDER=ollama` in `.env` (free, no key). Other options (Groq, Claude) are in [AI.md](AI.md). The dev server reloads on `.env` changes. With `AI_PROVIDER=none` the chat still works and answers that the assistant isn't configured; if Ollama isn't running, it answers that it couldn't reach the model.

Example messages: "Which tasks are overdue?", "Create the task Review deploy in Infra for Grace, due Friday", "Mark the footer task as done".

**Adding a tool:** write an input struct (with `Rules()` if it needs validation) and a function `func(ctx, in) (any, error)` that calls an action, then add an `ai.NewTool(...)` entry in `taskassistant.Tools()`. Tests call tools directly (`taskassistant.Tools()`) and drive the agent with a scripted `llms.Model` (see `tests/feature/assistant_test.go`), so they never call the real API.

## Database

| Migration | Tables | Used for |
|---|---|---|
| `create_users_table` | `users`, `sessions` | Accounts; web sessions (`SESSION_DRIVER=database`) |
| `create_cache_table` | `cache`, `cache_locks` | Cache (`CACHE_STORE=database`) |
| `create_jobs_table` | `jobs`, `job_batches`, `failed_jobs`, … | Queue (`QUEUE_CONNECTION=database`) |
| `create_notifications_table` (+ `add_body_…`) | `notifications` | One row per notification sent to a user (see above) |
| `create_projects_table`, `create_tasks_table` | `projects`, `tasks` | The task tracker |
| `create_conversations_table` | `conversations`, `messages` | Assistant chat history (`messages.tools` = JSON list of tools used) |

Connect a database client with: host `127.0.0.1`, port **`5433`**, user `postgres`, password `secret`, database `laravel`.

Tests use their own copy of the database (`laraveltest.RefreshDatabase`), so they never touch your data.

## Ports (side by side with `lara-rust-app`)

| Service | `lara-rust-app` | `lara-go-app` |
|---|---|---|
| App server | 8000 | **8001** (`SERVER_PORT`) |
| PostgreSQL | 5432 | **5433** |
| Redis | 6381 | **6382** |
| Mailpit (SMTP / inbox) | — | **1025 / 8025** |

## Running it

You need Go 1.27+, Node.js 22.18+ (or 24.11+ / 26+), Docker with Compose, and [Ollama](https://ollama.com/download) for the AI.

First time:

```sh
git clone https://github.com/sahdoio/lara-go-agents.git taskpilot && cd taskpilot
cp .env.example .env       # local defaults: Postgres on 5433, Mailpit, Ollama
go run . key:generate      # fills APP_KEY
docker compose up -d       # Postgres + Redis + Mailpit
npm install
ollama pull llama3.1       # ~4.9 GB, once; skip it and set AI_PROVIDER=none to run without AI
go run . migrate --seed    # tables + the test user and sample projects/tasks
npm run dev                # Go server + queue worker + Vite, with auto-reload
```

After that, `docker compose up -d` and `npm run dev` are all you need each day.

Then open **http://localhost:8001** and log in with `test@example.com` / `password`. Emails land in Mailpit at http://localhost:8025. Common setup problems are listed in the [README](../README.md#common-problems).

| Command | Purpose |
|---|---|
| `go test ./...` | Tests in `tests/feature/`: api, sessions (home redirect, login/logout/throttle), dashboard, users (CRUD, validation, guests, self-delete), notifications (welcome email, record, failure, job), notifications page (list, filter), tasks (page, filters, assignment emails, overdue), assistant (tool loop with a scripted LLM, history, ownership, not-configured reply, tool validation) |
| | Assertions use [testify](https://github.com/stretchr/testify): `require` stops the test (setup, errors), `assert` keeps going (checking values). HTTP/Inertia checks use the framework's own `AssertOK`, `AssertProp`, `AssertInvalid`, … |
| `go vet ./...` / `gofmt -w .` | Lint / format Go |
| `npm run types:check` / `npm run check` | Typecheck / lint the frontend |
| `npm run build` | Build frontend assets for production |
| `laravel route:list` | Show routes |
| `laravel migrate` / `migrate:fresh` | Database migrations |

## Deploying (short version)

Full walkthrough: **[DEPLOY.md](DEPLOY.md)**. Key facts:

- `go build -o app .` produces one binary with the Go code, migrations, the CLI, **and the HTML views** (embedded via `resources/resources.go`).
- The binary does **not** contain the compiled frontend: ship `public/` (with `public/build/`) and `storage/` next to it.
- Cross-compiling is one env var away: `GOOS=linux GOARCH=amd64 go build -o app .`

## Where to add things

| You want… | Add |
|---|---|
| Business logic / a use case | A function in `actions/` (grouped by domain file), called from handlers, listeners, jobs, or commands |
| A new screen | Handler package in `handlers/`, route in `routes/web.go` (inside the `Authenticate` group if it needs login), page in `resources/js/pages/` wrapped in `AppLayout`, menu entry in `AppLayout.tsx` |
| A JSON endpoint | Route in `routes/api.go` (served under `/api/...`) |
| A table | Migration in `database/migrations/` (registered in `migrations.go`), model in `models/`, factory in `database/factories/` |
| A CLI command | `commands/` |
| A new ability for the assistant | A tool in `ai/taskassistant/tools.go` that calls an action |
| A new AI agent | A package in `ai/<name>/` with its prompt, tools, and entry function |

Framework docs for the installed version: `.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh` prints the folder; online at https://laravel.com/go/docs.
