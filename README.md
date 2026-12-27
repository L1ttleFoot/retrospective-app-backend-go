# retrospective-app-backend-go

Бэкенд для совместного ретро/обсуждения: **Доска → Секция → Сообщение** — с реакциями, шаблонами, отчётами, модерацией и уведомлениями в Telegram.

Go 1.25, чистая архитектура: фичи в `internal/features/<feature>/{repository,service,transport}`, инфраструктура — в `internal/core/`.

## Стек

- **HTTP**: `net/http` (`http.ServeMux`), SSE для событий доски
- **Хранилища**: PostgreSQL (pgx/v5 + sqlc), Redis
- **События**: Kafka (`kafka-go`) через transactional outbox
- **Прочее**: JWT (access/refresh), Telegram Login, Prometheus + Grafana, zap

## Точки входа (`cmd/`)

| Бинарник | Назначение |
|---|---|
| `cmd/server` | HTTP API на `:8080`, pprof на `:6060`, SSE, метрики |
| `cmd/notification` | Консьюмер `board-events` → уведомления в Telegram |
| `cmd/moderation` | Консьюмер `board-events` → вердикт в `messages.moderated`, DLQ `board-events.dlq` |
| `cmd/exp` | Учебный HTTP-сервис на `:8090` (`GET /http`) |

## Быстрый старт

Нужны Docker и Go 1.25 (для локального запуска/тестов).

```bash
cp .env.example .env   
make up               
```

Поднимутся: backend (`:8080`),  PostgreSQL (`6543`), Redis, Kafka (`9092`) + Kafka UI (`:8090`), Prometheus (`:9090`), Grafana (`:3001`). Миграции накатываются автоматически сервисом `db-migrate` при старте.

Проверка: `GET http://localhost:8080/health`.

Локальный запуск без Docker-образа приложения:

```bash
make run    
make run2  
```

Остановка: `make down`, полная очистка с томами — `make clean`.

## Конфигурация

Все переменные окружения — в `.env.example`. Обязательные: `POSTGRES_*`, `REDIS_*`, `KAFKA_BROKERS`, `ACCESS_TOKEN_SECRET`, `REFRESH_TOKEN_SECRET`, `ADDR`, `LOGGER_LEVEL`; для `notification` также `TG_TOKEN`, `TG_CHAT_ID`.

## Разработка

```bash
go build ./... && go vet ./... && go test ./...
```

Тесты не требуют Postgres/Redis/Kafka: репозитории подменяются фейками.

| Команда | Что делает |
|---|---|
| `make migrate seq="name"` | создать пару миграций up/down |
| `make migrate-up` / `migrate-down` | применить / откатить все миграции |
| `make migrate-up-one` / `migrate-down-one` | шаг на одну миграцию |
| `make sqlc-gen` | перегенерировать `db/` после правки `queries/` или миграций |
| `make kafka-read` / `make kafka-topics` | читать/список топиков Kafka |

`db/*.go` сгенерирован sqlc — руками не править.

## Как ходят события

1. Создание сообщения в одной транзакции пишет сообщение и строку в `outbox` (`CreateMessageWithOutbox`).
2. Горутина outbox-релея (`internal/core/outbox`) раз в 500 мс публикует неопубликованное в Kafka-топик `board-events`.
3. `notification` читает `board-events` и шлёт уведомление в Telegram; `moderation` пишет вердикт в `messages.moderated`.
4. Клиенты получают live-события по SSE: `GET /api/events/boards/{boardId}` (`message.created|updated|moved|deleted`).

## API

- Доски: `/api/boards`, секции: `/api/sections`, сообщения: `/api/messages`, отчёты: `/api/reports/boards/{boardId}`, шаблоны: `/api/templates`
- Авторизация: `Authorization: Bearer <access_token>` на write-роутах
- Метрики: `GET /api/metrics`, health: `GET /health`
- Коллекция запросов — в `golang-bruno/`

## CI и образы

- `.github/workflows/ci.yml` — на PR: `go vet`, `go test -race`, `go build`.
- `.github/workflows/publish.yml` — на push в `main` и теги `v*`: CI, затем сборка и публикация четырёх образов в GHCR (`linux/amd64` + `linux/arm64`).

Образы: `ghcr.io/l1ttlefoot/retrospective-app-backend-go:<service>`, где `<service>` — `server`, `notification`, `moderation` или `exp` (один Dockerfile, сборка через `--build-arg SERVER_PATH=cmd/<service>/main.go`, Go-бинарник кросс-компилируется в Alpine-рантайм).

Локальная сборка и пуш:

```bash
docker build --build-arg SERVER_PATH=cmd/server/main.go -t ghcr.io/l1ttlefoot/retrospective-app-backend-go:server .
docker push ghcr.io/l1ttlefoot/retrospective-app-backend-go:server
```

Стянуть и запустить готовые образы (свой компьютер или сервер):

```bash
docker compose pull && docker compose up -d
```

В `docker-compose.yaml` у сервисов одновременно `image:` и `build:`: `docker compose pull` берёт готовые образы из GHCR, а `make up` (`up --build`) по-прежнему собирает локально; `retro-frontend` в GHCR нет, он собирается из `../retrospective-app`.

Пакет в GHCR по умолчанию приватный: для пула на сервере нужен `docker login ghcr.io` с токеном `read:packages` либо публикация пакета.