# Notes API

A REST API for personal notes, built with Go, Gin, GORM, PostgreSQL and JWT.

## Run it

You need Go 1.26+ and Docker.

```bash
cp .env.example .env      # then edit the passwords and secret (skip if you already have .env)
docker compose up -d      # starts PostgreSQL
go run ./cmd/api          # run from the project root so .env is found
```

The API listens on `http://localhost:8080` unless `APP_PORT` says otherwise.

## Endpoints

All paths start with `/api/v1`. Everything except register, login, refresh and
logout needs `Authorization: Bearer <token>`.

| Method | Path | Description | Success |
|---|---|---|---|
| POST | `/auth/register` | Create an account (`name`, `email`, `password`) | 201 |
| POST | `/auth/login` | Get tokens (`email`, `password`) | 200 |
| POST | `/auth/refresh` | Get new tokens (`refresh_token`) | 200 |
| POST | `/auth/logout` | Revoke a refresh token (`refresh_token`) | 204 |
| GET | `/auth/me` | Your account | 200 |
| POST | `/notes` | Create a note (`title`, `body`, `priority`) | 201 |
| GET | `/notes` | List your notes, newest first | 200 |
| GET | `/notes?title=milk` | Search your notes by title, ignoring case | 200 |
| GET | `/notes?sort=title&order=asc` | Sort by `created_at`, `updated_at` or `title` | 200 |
| GET | `/notes/:id` | Get one note | 200 |
| PUT | `/notes/:id` | Replace a note's title, body and priority | 200 |
| DELETE | `/notes/:id` | Delete a note | 204 |
| GET | `/admin/dashboard` | Admins only | 200 |
| GET | `/admin/users` | List all users (admins only) | 200 |

Editing or deleting someone else's note returns 403; reading it returns 404.
Admins may delete any note, but not edit it.

`PUT` replaces the whole note: if you leave out `body` it becomes empty, and if
you leave out `priority` it becomes `medium`.

## Validation

| Field | Rule |
|---|---|
| `title` | Required, 2 to 200 characters |
| `body` | At most 10000 characters |
| `priority` | `low`, `medium` (default) or `high` |

## Accounts

- Passwords are 8 to 72 bytes long and stored only as bcrypt hashes.
- Register and login return `token` (valid 15 minutes) and `refresh_token`
  (valid 7 days).
- Each refresh token works once: refreshing returns a new one.
- Logout revokes the refresh token. An access token already issued keeps
  working until it expires.
- New accounts have the role `user`. To make an admin, then log in again:

```bash
docker compose exec postgres psql -U postgres -d notes_db \
  -c "UPDATE users SET role = 'admin' WHERE email = 'you@example.com';"
```

## Security

- Each IP may make 100 requests per minute, and 5 login attempts per minute.
  Going over returns 429 with a `Retry-After` header. The counts are kept in
  memory, so they reset on restart.
- `CORS_ALLOWED_ORIGINS` lists the websites allowed to call the API from a
  browser. A browser request from any other website gets an empty 403.
- Request bodies are limited to 1 MiB.
- See [docs/security.md](docs/security.md) for the SQL review and
  vulnerability scan.

## Errors

Every error has the same shape. `details` appears only for validation errors.

```json
{
  "success": false,
  "message": "Validation failed",
  "error": "VALIDATION_ERROR",
  "details": [{ "field": "title", "message": "must be at least 2 characters" }]
}
```

| Status | `error` codes |
|---|---|
| 400 | `VALIDATION_ERROR`, `INVALID_REQUEST`, `INVALID_ID`, `INVALID_INPUT` |
| 401 | `UNAUTHORIZED`, `INVALID_CREDENTIALS`, `INVALID_REFRESH_TOKEN` |
| 403 | `FORBIDDEN` |
| 404 | `NOTE_NOT_FOUND`, `NOT_FOUND`, `ROUTE_NOT_FOUND` |
| 409 | `EMAIL_EXISTS` |
| 413 | `BODY_TOO_LARGE` |
| 429 | `RATE_LIMITED` |
| 500 | `INTERNAL_ERROR` |

## Project layout

| Folder | Responsibility |
|---|---|
| `cmd/api` | Starts the app and connects the layers |
| `internal/handler` | HTTP: read the request, call a service, write the response |
| `internal/service` | Business rules |
| `internal/repository` | Database queries |
| `internal/model` | Database models |
| `internal/config` | Environment variables |
| `internal/database` | PostgreSQL connection |
| `internal/middleware` | Authentication, roles and errors |
| `internal/platform` | Small shared helpers (JWT, errors) |
| `pkg/response` | Error response format |

## Test

The integration tests need PostgreSQL (`docker compose up -d`). Each one makes
a temporary database, using the settings in `.env`, and drops it afterwards.

```bash
go test -race -coverprofile=cover.out ./...   # everything
go tool cover -func=cover.out                 # coverage report
go test -short ./...                          # no database needed
go vet ./...
```

A Postman collection is in `postman/`. Run **Register** or **Login** first; the
token is saved for the other requests.
