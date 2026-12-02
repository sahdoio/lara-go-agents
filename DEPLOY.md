# Deploying to Production

How to take this app from `npm run dev` on your machine to a real server. Based on the framework's own deployment guide (`deployment.md` in the folder `.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh` prints), applied to this project.

## The mental model

**Go compiles your code ahead of time into one native executable.** The server runs that executable directly. No Go toolchain, Node, or PHP is installed in production (Node only if you turn on SSR).

```
┌──────────────── your build machine / CI ────────────────┐
│ go build -o app .     ──►  app            (Go + views + migrations + CLI)
│ npm run build         ──►  public/build/  (React/TS/Tailwind → JS + CSS)
└──────────────────────────────────────────────────────────┘
                              │ copy
                              ▼
┌──────────────────── production server ───────────────────┐
│ /srv/lara-go-app/                                         │
│   app                    ← the binary                     │
│   public/                ← favicon + build/ (frontend)    │
│   storage/               ← logs, local files (writable)   │
│   .env                   ← production settings            │
└───────────────────────────────────────────────────────────┘
      ▲ HTTPS                        │ SQL
   browser ── Caddy/Nginx/LB ──►  binary  ──►  PostgreSQL (+ Redis, optional)
```

## What the binary contains

- all Go code (routes, handlers, middleware, models)
- the migrations (registered in Go, so `migrate` works without source files)
- `resources/views/app.html`, embedded with `//go:embed` in `resources/resources.go`
- the whole CLI: serve (default), `migrate`, `db:seed`, `queue:work`, `schedule:run`, `key:generate`, `route:list`, …

It reads from disk at runtime:

| Directory | Why |
|---|---|
| `public/` | Static files, including `public/build/` from `npm run build` (hashed JS/CSS + `manifest.json`) |
| `storage/` | Logs and local files. Must be writable |
| `bootstrap/ssr/` | Only with server-side rendering |

Start the binary from the app folder (systemd `WorkingDirectory=`, Docker `WORKDIR`), or set `APP_BASE_PATH`.

> **Never ship `public/hot`.** It exists only while `vp dev` runs and makes pages load assets from the Vite dev server. It's in `.gitignore`; exclude it from deploy copies too.

## Building for another OS/CPU

Unlike Rust, Go cross-compiles with no extra tooling:

```sh
npm run build
GOOS=linux GOARCH=amd64 go build -o app .   # x86_64 VPS
GOOS=linux GOARCH=arm64 go build -o app .   # ARM (Graviton, Hetzner CAX)
```

## Production settings (`.env` or host variables)

Start from `.env.example` and change at least:

```ini
APP_ENV=production
APP_DEBUG=false                    # true shows errors and stacks to everyone
APP_KEY=base64:...                 # new key: ./app key:generate --show
APP_URL=https://your-domain.com

SERVER_HOST=0.0.0.0                # default 127.0.0.1 only accepts local connections
SERVER_PORT=8000

DATABASE_URL=postgres://user:password@db-host:5432/laravel

LOG_CHANNEL=stderr
SESSION_DRIVER=database            # or redis
CACHE_STORE=database               # or redis
QUEUE_CONNECTION=database          # or redis / sqs
```

| Variable | Default | Meaning |
|---|---|---|
| `SERVER_SHUTDOWN_TIMEOUT` | 20 (s) | On `SIGTERM`, how long in-flight requests get to finish |
| `SERVER_MAX_CONNECTIONS` | 8192 | Concurrent TCP connection cap. Lower it on small machines |
| `INERTIA_SSR` | false | Server-side rendering of React pages |
| `MAIL_MAILER`, `RESEND_API_KEY` | `log` | Real email sending |
| `FILESYSTEM_DISK`, `AWS_*` | `local` | S3-compatible storage for uploads |

In production Laravel only answers requests for the host in `APP_URL` (and its subdomains); others get `400`.

## The processes you run

| Process | Command | Needed when |
|---|---|---|
| **Web server** | `./app` | Always |
| **Queue worker** | `./app queue:work` | When you dispatch jobs |
| **Scheduler** | `./app schedule:run` every minute (cron) | When you have scheduled tasks (`inspire` hourly) |
| **Migrations** | `./app migrate --force` | Once per deploy, before the new version serves traffic |

## Every deploy, step by step

1. **Build**: `npm ci && npm run build`, then `GOOS=linux GOARCH=amd64 go build -o app .`
2. **Copy** the binary, `public/` (without `hot`), and `storage/` (first time) to the server.
3. **Migrate**: `./app migrate --force`
4. **Restart** the web server; run `./app queue:restart` so workers pick up the new binary.

## Checking the artifacts before you ship

Build the release folder once, then check it:

```sh
npm ci && npm run build
mkdir -p release/lara-go-app
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o release/lara-go-app/app .
rsync -a --exclude hot public release/lara-go-app/
rsync -a --exclude 'logs/*' storage/ release/lara-go-app/
tar czf release/lara-go-app.tar.gz -C release lara-go-app
```

| Check | Command | Expect |
|---|---|---|
| Binary targets the server | `file release/lara-go-app/app` | `ELF 64-bit LSB executable, x86-64, statically linked` |
| No dev-server pointer | `test ! -e release/lara-go-app/public/hot` | exit 0 |
| Manifest exists | `cat release/lara-go-app/public/build/manifest.json` | entries for `resources/js/app.tsx` and `resources/css/app.css` |
| Every manifest file exists | loop over `file` and `css` in the manifest | nothing missing |
| Same bytes on the server | `shasum -a 256 release/lara-go-app.tar.gz` here, `sha256sum` there | equal hashes |

Then smoke-test the same layout in production mode (on a Mac, build a native binary into the folder, since the Linux one won't run there):

```sh
APP_ENV=production APP_DEBUG=false APP_KEY=$(./app key:generate --show) \
APP_URL=http://localhost:8091 SERVER_PORT=8091 DATABASE_URL=postgres://... ./app

curl -i localhost:8091/up                                   # 200
curl -s localhost:8091/ | grep -o '/build/assets/[^"]*'     # hashed assets, no @vite/client or :5173
curl -I localhost:8091/build/assets/app-<hash>.js           # 200 text/javascript
curl -o /dev/null -w '%{http_code}' -H 'Host: evil.com' localhost:8091/   # 400
```

On the server after a deploy: `systemctl status lara-go-app lara-go-app-queue`, `journalctl -u lara-go-app -n 50`, `curl -I https://your-domain.com/up`, and open the site with DevTools → Network to see `/build/assets/*` load with `200`.

## Option A: a VPS (Hetzner, DigitalOcean, AWS EC2, …)

```sh
sudo apt install -y ca-certificates caddy postgresql
sudo useradd --system --home /srv/lara-go-app app
sudo mkdir -p /srv/lara-go-app && sudo chown app: /srv/lara-go-app
```

`/etc/systemd/system/lara-go-app.service`:

```ini
[Unit]
Description=lara-go-app web
After=network.target

[Service]
User=app
WorkingDirectory=/srv/lara-go-app
ExecStart=/srv/lara-go-app/app
Restart=always
TimeoutStopSec=30

[Install]
WantedBy=multi-user.target
```

`lara-go-app-queue.service`: same, with `ExecStart=/srv/lara-go-app/app queue:work`. Scheduler via `crontab -u app -e`:

```
* * * * * cd /srv/lara-go-app && ./app schedule:run >> /dev/null 2>&1
```

HTTPS with Caddy (`/etc/caddy/Caddyfile`):

```
your-domain.com {
    reverse_proxy 127.0.0.1:8000
}
```

Trust the proxy in `bootstrap/app.go`, so `r.IP()` (used by the login throttle) is the visitor's address and URLs start with `https://`:

```go
Middleware: func(m *laravel.Middleware, cfg *config.Config) {
	m.Proxies = []string{"127.0.0.1"}
	// ... existing middleware ...
},
```

Deploy script:

```sh
npm run build && GOOS=linux GOARCH=amd64 go build -o app .
rsync -az --exclude hot public app@server:/srv/lara-go-app/
rsync -az app app@server:/srv/lara-go-app/app.new
ssh app@server 'cd /srv/lara-go-app && mv app.new app && ./app migrate --force && ./app queue:restart'
ssh root@server 'systemctl restart lara-go-app'
```

## Option B: Docker (Fly.io, Railway, Render, Cloud Run, ECS, Kubernetes)

`Dockerfile`:

```dockerfile
# 1. Frontend assets
FROM node:24-bookworm-slim AS assets
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

# 2. Go binary
FROM golang:1.27-bookworm AS server
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o app .

# 3. Runtime
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=server /app/app ./app
COPY --from=assets /app/public ./public
COPY --chown=nonroot storage ./storage
ENV APP_ENV=production APP_DEBUG=false SERVER_HOST=0.0.0.0 SERVER_PORT=8000 LOG_CHANNEL=stderr
EXPOSE 8000
CMD ["./app"]
```

`.dockerignore`:

```
app
node_modules
.env
public/hot
public/build
storage/logs/*
.idea
```

Try it against the Compose Postgres:

```sh
docker build -t lara-go-app .
docker run --rm -p 8001:8000 \
  -e APP_KEY=base64:... \
  -e APP_URL=http://localhost:8001 \
  -e DATABASE_URL=postgres://postgres:secret@host.docker.internal:5433/laravel \
  lara-go-app
```

On the platform: web = default command; worker = `./app queue:work`; migrations = release/pre-deploy command `./app migrate --force`; scheduler = cron running `./app schedule:run`; health check = `GET /up`; set `m.Proxies` to the platform's network (or `"*"` if it replaces `X-Forwarded-For`).

## Option C: Laravel Cloud

Connect the Git repo and set:

```sh
# Build commands
npm ci && npm run build
go build -o app .

# Deploy commands
./app migrate --force
```

Cloud sets the port, `APP_KEY`, trusted proxies, and HTTPS on its own.

## Which one?

| | VPS + systemd | Docker platform | Laravel Cloud |
|---|---|---|---|
| Cost | Lowest (fixed) | Low–medium | Pay per use |
| Setup effort | Most | Medium | Least |
| Scaling | Manual | Platform-managed | Automatic |

## Optional: server-side rendering (SSR)

1. Build with `npm run build:ssr` (also writes `bootstrap/ssr/`).
2. Ship `bootstrap/ssr/` and install Node on the server/image.
3. Run `npm run ssr` as another process.
4. Set `INERTIA_SSR=true`.

## Pre-launch checklist

- [ ] `APP_ENV=production`, `APP_DEBUG=false`, a fresh `APP_KEY`, correct `APP_URL`
- [ ] Binary built for Linux and the server's CPU
- [ ] `public/build/` present, `public/hot` absent, `storage/` writable
- [ ] `migrate --force` runs on each deploy, from one place
- [ ] Queue worker running and restarted on each deploy
- [ ] Scheduler running
- [ ] HTTPS in front, `m.Proxies` configured
- [ ] Health check on `/up`
- [ ] Database backups enabled
