# Project guide

Go HTTP application built on [go-framework](https://github.com/JDarwind/go-framework). The framework holds the core logic (configuration, HTTP helpers, database drivers); this repository holds only the application. Check the framework README before writing a helper: it probably exists.

## Structure

| Path | Content |
|---|---|
| `cmd/api` | HTTP entry point: `framework.New`, routes, `Run`. Never build the server by hand; startup and shutdown code goes in `f.Use` |
| `cmd/cli` | Command line (cobra), one file per command in `cmd/cli/cmd` |
| `project/project.go` | All settings, in `project.Config()`; custom values in `ApplicationConfigs` |
| `features/features.go` | Framework features, only on/off. No settings or start code here |
| `migrations` | golang-migrate SQL files, applied at startup |
| `internals/routes` | Routes and handlers, registered in `NewRouter()` |
| `internals/requests` | One struct per request, with `json`, `query` and `validate` tags |
| `internals/middlewares` | Application middlewares (`func(http.Handler) http.Handler`), applied with `httpkit.Chain`. Create it when needed |

## API contract

Every response is `{"status", "response", "request_id"}`. Never write JSON by hand: use `httpkit.NewResponse(w, r)`.

- Success: `Success`, `Created` (201), `Accepted` (202), `NoContent` (200 with `null`, never 204).
- Lists: `Items` for small fixed sets; every collection of resources is paginated with `httpkit.ParsePage` and `Paginated`. Query with `page.Clamp(total).Offset()`. An empty collection is a success, not a 404.
- Errors: `Error(err)` with a predefined `httpkit.Err...` when one fits, otherwise declare it once with `httpkit.NewError(status, "snake_case_code", "English message")`. `code` is part of the contract; `message` may change.
- Never send stack traces, SQL, error texts or submitted values to the client.
- `snake_case` field names, integer IDs, ISO 8601 UTC dates, `null` for absent values, `[]` for empty lists. Omit a section the caller may not see.

Handler pattern:

```go
data, problem := httpkit.ValidateRequest(r, &requests.HelloRequest{})
if problem != nil {
	httpkit.NewResponse(w, r).Error(problem)
	return
}
req := data.(requests.HelloRequest)
```

Register routes with the method: `mux.HandleFunc("GET /users/{id}", handler)`.

## Logging

- One JSON line per request is already written: do not add a logging middleware.
- Log with `slog.InfoContext(r.Context(), ...)` so that lines carry `request_id`. Background work: `context.WithoutCancel(r.Context())`.
- After authentication call `httpkit.SetIdentity(ctx, userID, workspaceID)`.
- Never log passwords, tokens, cookies, `Authorization` headers or request bodies.

## Configuration

- Read the environment with `config.GetEnv(name, default)`, only in `project/`. Add new variables to `.env.example`.
- Database: turn `feature.Database` on; connections are declared in `project.Config().Databases`.
- Migrations: `feature.Migration` (on, runs only with the database) creates the database if missing and applies `migrations/`. It uses the `default` connection unless `Migrations.Connection` says otherwise.

## Commands

`just build`, `just run`, `just air`, `just tidy`, `just clean` (Linux and Windows).

In a workspace with a `go.work` file the local framework is used: before releasing, check `GOWORK=off go build ./...`, which uses the version in `go.mod`.
