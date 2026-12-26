# axios

Telegram bot for selling V2Ray configs. This repository currently contains the project boilerplate and the `/ping` command.

## Requirements

- Go 1.27.5+
- A C compiler (`gcc`) for `go-sqlite3`
- `make`
- `golangci-lint` v2
- `sqlc`

## Configuration

Copy `.env.example` to `.env` and fill in the values:

- `APP_ENV`: `development` or `production` (required)
- `BOT_TOKEN`: Telegram bot token (required)
- `DB_PATH`: SQLite database path (required)
- `TELEGRAM_PROXY_URL`: proxy URL (required in development, ignored in production)

In development all Telegram traffic goes through the proxy. In production the bot connects directly and ignores proxy environment variables such as `HTTP_PROXY`.

## Commands

```sh
make run    # run the bot using variables from .env
make build  # build bin/bot (or bin/bot.exe) with -trimpath -ldflags="-s -w"
make gen    # generate sqlc code when sqlc.yaml exists
make lint   # run golangci-lint
make test   # run tests
make check  # codegen drift, lint, and tests
```

SQLite uses WAL mode, `busy_timeout`, and foreign keys. Migrations live in `internal/platform/sqlite/migrations`, are embedded in the binary, and run at startup.

## Telegram package layout

- `internal/telegram`: bot construction, Telegram HTTP client, token redaction.
- `internal/telegram/handlers`: command and callback handlers, registered in `register.go`.
- `internal/telegram/ui`: Persian texts and shared Rich Message/button builders.
- `internal/telegram/internal/testsupport`: local fake Telegram API shared by tests.
