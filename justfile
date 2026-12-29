set shell := ["bash", "-cu"]
set windows-shell := ["powershell.exe", "-NoLogo", "-NoProfile", "-Command"]

ldflags := ""

default: build

build: build-api build-cli

[linux]
build-api:
    go build -v -ldflags="{{ldflags}}" -o ./bin/api ./cmd/api

[windows]
build-api:
    go build -v -ldflags="{{ldflags}}" -o ./bin/api.exe ./cmd/api

[linux]
build-cli:
    go build -v -ldflags="{{ldflags}}" -o ./bin/cli ./cmd/cli

[windows]
build-cli:
    go build -v -ldflags="{{ldflags}}" -o ./bin/cli.exe ./cmd/cli

run: run-api

run-api:
    go run ./cmd/api

# Live reload (needs air installed)
[linux]
air:
    air -c .air.toml

# Live reload (needs air installed)
[windows]
air:
    air -c .air.windows.toml

tidy:
    go mod tidy

[linux]
clean:
    rm -rf ./bin

[windows]
clean:
    if (Test-Path ./bin) { Remove-Item -Recurse -Force ./bin }
