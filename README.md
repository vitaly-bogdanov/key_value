# Key-Value store

In-memory HTTP JSON key-value store with TTL, LRU eviction, periodic snapshots and a write-ahead journal.

## Run

```bash
cp .env.example .env   # при необходимости поправьте пути
make run-server        # слушает HTTP_HOST:HTTP_PORT (по умолчанию :8080)
```

Сервер загружает `.env` при старте (`godotenv`). Нужные переменные — в `.env.example`.

Клиент:

```bash
go run ./cmd/client --op SET --key user --value 1 --ttl 60
go run ./cmd/client --op GET --key user --value - --ttl 60
```

## API

`POST /values` с JSON:

```json
{"op":"SET","key":"user","value":"1","ttl":60}
```

Поддерживаемые `op`: `SET`, `GET`, `DELETE`, `INCR`, `DECR`, `EXISTS`, `RENAME`, `KEYS`.

| Ситуация | HTTP |
|----------|------|
| успех | 200 |
| ошибка валидации / невалидное значение | 400 |
| ключ не найден | 404 |
| прочие ошибки | 500 |

## Persistence

1. **Snapshot** (`STORAGE_FILE_PATH`) — периодически и при shutdown.
2. **Journal** (`JOURNAL_FILE_PATH`) — WAL: мутации пишутся в журнал до применения к store; при старте журнал проигрывается поверх снимка и очищается.

## Test

```bash
go test ./...
# или
make test
```
