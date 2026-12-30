Go skeleton Repository

# Important
This project is maintained by a third party and is not affiliated in any way with the Go authors or maintainers.

This repository contains opinionated code intended to speed up the bootstrapping of your application. Nevertheless, this repository is not a complete or standalone application and must not be considered production-ready by design.

Before using any part of this code in production, make sure you fully understand which components are required and whether they fit your project’s requirements.

# Versioning
Every push to `master` creates the next patch tag. To raise minor or major, tag by hand in the same push (`git tag v1.1.0 && git push origin master v1.1.0`); numbering continues from there.

# Using this repository as template

To use this repository, you need to have the gonew tool installed.

Once installed, you can run the following command:

```bash
gonew github.com/JDarwind/go-skeleton-starter <your-namespace> <path-to-your-project>
```

## Example 
Assume your namespace is:
```bash
github.com/your_user/your_awesome_project
```
You can run:

```bash
gonew github.com/JDarwind/go-skeleton-starter github.com/your_user/your_awesome_project
```
This will create a folder named `your_awesome_project` in the directory where you ran the command.

## Example (Current Directory)
If you want to create the project in the current directory instead of a subfolder, you can run:

```bash
gonew github.com/JDarwind/go-skeleton-starter github.com/your_user/your_awesome_project .
```

# Installing GONEW
To install gonew, follow the installation instructions in the official documentation available at this link:

https://pkg.go.dev/golang.org/x/tools/cmd/gonew

# NOTES
- The official documentation link may change over time, as this project is not maintained or affiliated in any way with the Go authors or maintainers.

- Support for any tool such as `gonew` will not be provided nor guaranteed, since there is no affiliation between this project, or it's author and the gonew authors.

- `gonew` is used in this README only as an example. Other alternatives may exist or be introduced in the future.


# Please note
The core logic (configuration, HTTP helpers, database drivers) lives in [go-framework](https://github.com/JDarwind/go-framework), documented there. This repository only holds an example application:

- `project/`: project and application configuration, a single `project.Config()` that overrides server settings and adds custom values.
- `features/`: which framework features are on. Only on/off; settings stay in `project/`.
- `internals/`: example routes and request. Structure and conventions are in `AGENTS.md`.
- `cmd/api`, `cmd/cli`: entry points.

```go
f := framework.New(project.Config, features.All())
f.Routes(func() (http.Handler, error) { return routes.NewRouter(), nil })
log.Fatal(f.Run())
```

The framework loads the configuration, starts the features, serves the routes and shuts down cleanly. Add your own startup and shutdown code with `f.Use`, change the web server with `f.ConfigureServer` (see the framework README).

# Commands
Tasks are in the `justfile` ([just](https://github.com/casey/just)), with Linux and Windows variants: `just build`, `just run`, `just air`, `just tidy`, `just clean`. `just air` uses `.air.toml` on Linux and `.air.windows.toml` on Windows.

# Database
The database is off by default. To use it set `feature.Database: true` in `features/features.go` and fill the `DB_*` variables in `.env` (see `.env.example`). To use MySQL, replace `postgres.FromEnv` with `mysql.FromEnv` in `project/project.go`.

# Migrations
With the database on, startup creates the database named in `DB_DATABASE` if it is missing and applies the pending files of `migrations/` (see `migrations/README.md`). A failed migration stops the startup. The user needs the right to create databases only when the database is missing (in the compose file the MySQL `app_user` can only use `my_database`).

To migrate another connection, or to turn migrations off (`feature.Migration: false`):

```go
Databases:  map[string]database.Connector{"default": postgres.FromEnv, "legacy": mysql.FromEnv},
Migrations: migration.Config{Connection: "legacy", Source: migrations.FS},
```
