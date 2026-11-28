# Key-Value store

In-memory TCP key-value store with TTL, LRU eviction, periodic snapshots and a write-ahead journal.

## Run

```bash
cp .env.example .env   # при необходимости поправьте пути
make run-server        # слушает TCP_HOST:TCP_PORT (по умолчанию :6379)
```

Сервер загружает `.env` при старте (`godotenv`). Нужные переменные — в `.env.example`.

Клиент шлёт одну строку команды и печатает ответ:

```bash
go run ./cmd/client set -ttl 60 user 1
go run ./cmd/client get user
```

## Protocol

Одно TCP-соединение, одна команда на строку. Ключ и значение — одно слово без пробелов. Ответ — одна строка: `OK ...` или `ERR ...`.

```text
SET user 1 60
OK 1
GET user
OK 1
EXISTS user
OK true
INCR user
OK 2
DECR user
OK 1
KEYS
OK user
RENAME user account
OK 1
DELETE account
OK 1
SUBSCRIBE user
OK
MSG user SET 1
```

Команды: `SET`, `GET`, `DELETE`, `INCR`, `DECR`, `EXISTS`, `RENAME`, `KEYS`, `SUBSCRIBE`, `UNSUBSCRIBE`.

`SUBSCRIBE` оставляет соединение открытым. Когда ключ меняют с другого соединения, сервер сам пишет строку `MSG <ключ> <операция> <значение>`. `RENAME` шлёт сообщение подписчикам старого и нового ключа. Истечение TTL и вытеснение LRU приходят как `MSG <ключ> EXPIRE <значение>`.

## Persistence

1. **Snapshot** (`STORAGE_FILE_PATH`) — периодически и при shutdown.
2. **Journal** (`JOURNAL_FILE_PATH`) — WAL: мутации пишутся в журнал до применения к store; при старте журнал проигрывается поверх снимка и очищается.

## Test

```bash
go test ./...
# или
make test
```
