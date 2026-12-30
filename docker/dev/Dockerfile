FROM golang:1.27-alpine

WORKDIR /app
# Fetch the framework straight from GitHub, not through the public Go proxy.
ENV GOPRIVATE=github.com/JDarwind/*

RUN apk add --no-cache git ca-certificates bash && \
    go install github.com/air-verse/air@v1.68.0

COPY go.mod go.sum ./
RUN go mod download

COPY . .

COPY .air.toml ./.air.toml


CMD ["air", "-c", ".air.toml"]