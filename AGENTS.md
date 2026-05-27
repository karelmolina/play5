# Go5 — Agent Context

## Stack
- Go 1.26.1, Fiber v3, GORM/PostgreSQL, JWT (golang-jwt/jwt/v5)
- Module: `github.com/karelmolina/go5`

## Dev Server
```bash
air              # uses .air.toml (builds ./tmp/main, then runs with APP_ENV=dev)
```
- **Do not** use `go run ./cmd/api` — it skips the env wrapper and build pipeline.

## Required Env Vars
```
JWT_SECRET=<min 32 chars>    # app panics at startup if shorter
PORT=3000
DB_HOST, DB_PORT, DB_USER, DB_PASSWORD, DB_NAME
```
Copy from `.env.example` → `.env`. The app loads `.env` automatically at startup via `godotenv`.

## Migrations
No migration CLI. `database.ConnectDB()` runs `AutoMigrate(&model.User{}, &model.Event{}, &model.EventResponse{})` on every startup. Drop/recreate for schema changes.

## Test Commands
```bash
go test ./...                          # all tests
go test -run TestHashAndCheck ./...    # single test
go vet ./...                           # type check (no golangci-lint installed)
```

## API Base
```
http://localhost:3000/api/v1
```

## Routes
| Route | Auth | Notes |
|-------|------|-------|
| `GET /health` | — | DB status check |
| `GET /positions` | — | Public, translated |
| `POST /register`, `POST /login` | — | Public |
| `GET /me`, `PATCH /me` | JWT | Current user profile & update |
| `GET /users`, `PATCH /users/:id/approve`, `PATCH /users/:id/role` | JWT + Admin | `?page=&per_page=` + `?isApproved=true\|false` |
| `POST /events`, `GET /events`, `GET /events/:id`, `PATCH /events/:id`, `DELETE /events/:id` | JWT (+Admin for mutating) | |
| `POST /events/:id/responses`, `PATCH /events/:id/responses/me`, `GET /events/:id/responses/me` | JWT | |
| `GET /events/:id/responses` | JWT + Admin | |

> **Note:** `POST /me/photo` is planned but not yet implemented.

## i18n
Language via `Accept-Language` header or `?lang=en|es`.

## HTTP Requests / API Testing
API request files for [kulala.nvim](https://neovim.getkulala.net/) live in `requests/`:

```bash
requests/
├── api.http                  # All requests
├── http-client.env.json      # Environments (local, dev)
└── scripts/
    ├── pre-load-state.lua    # Loads persisted tokens/ids
    ├── post-login.lua        # Saves user token
    ├── post-login-admin.lua  # Saves admin token
    └── post-create-event.lua # Saves event id
```

Run a request in Neovim with kulala (`<Ctrl-j>` by default). Login first to persist tokens, then run any authenticated request.

## Key Files
- `cmd/api/main.go` — entry point
- `database/connect.go` — DB connect + AutoMigrate
- `router/router.go` — route definitions
- `router/middleware.go` — auth & admin middleware
- `internal/utils/jwt.go` — JWT secret management
- `internal/utils/password.go` — bcrypt
- `model/user.go`, `model/event.go` — GORM models
