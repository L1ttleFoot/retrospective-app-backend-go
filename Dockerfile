FROM golang:1.25-alpine

WORKDIR /app

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY cmd ./cmd
COPY db ./db
COPY internal ./internal

ARG SERVER_PATH=cmd/server/main.go
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -ldflags="-s -w" -o /app/exe ${SERVER_PATH}

CMD ["/app/exe"]