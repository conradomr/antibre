# Antibre server

Go API with PostgreSQL and a WhatsApp bridge (whatsmeow).

## Requirements

- Go 1.27+
- PostgreSQL 16+

## Setup

```bash
# 1. create the database
createdb antibre        # or: psql -c 'CREATE DATABASE antibre'

# 2. configure the environment
cp .env.example .env    # then export the variables (or use direnv)
export DATABASE_URL="postgres://postgres:postgres@localhost:5432/antibre?sslmode=disable"

# 3. install dependencies
go mod tidy

# 4. run
go run .
```

Migrations run automatically on startup (`migrations/*.sql`, tracked in
`schema_migrations`).

## Environment variables

| Variable | Default | Description |
| --- | --- | --- |
| `DATABASE_URL` | — (required) | PostgreSQL connection string |
| `BIND_ADDR` | `127.0.0.1` | Address the HTTP server listens on |
| `PORT` | `8787` | HTTP port |
| `WEB_DIR` | `./web` | Compiled frontend to serve (optional) |
| `COOKIE_SECURE` | `false` | Set `true` when served over HTTPS |

## API

- `GET /api/health` – database and WhatsApp status (public)
- `POST /api/setup` – create the first user
- `POST /api/login` / `POST /api/logout`
- `GET /api/me`
- `GET|POST|DELETE /api/users` (authenticated)
- `GET /api/status`, `GET /api/whatsapp/qr` (SSE), `POST /api/whatsapp/logout`
- `GET /api/chats`, `GET /api/avatar?chat=…`, `GET /api/media?id=…`, `GET /api/messages?chat=…`, `POST /api/send`
