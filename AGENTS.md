# AGENTS.md

Go Telegram bot that sells V2Ray configs, provisioned on a remote 3x-ui panel. Storage is SQLite.

## Verify

- `make gen` regenerates sqlc code.
- `make check` (codegen drift, lint, tests) must pass before a task is done.

## Boundaries

- Business logic lives in `internal/<feature>/`. `internal/telegram/` only translates updates into service calls.
- Telegram handlers live in `internal/telegram/handlers`, UI builders and texts in `internal/telegram/ui`, and shared test fakes in `internal/telegram/internal/testsupport`.
- Only `internal/xui/` talks to the panel. Features never import `xui` or `telegram`: declare an interface in the feature's `ports.go` and wire it in `internal/app/`.
- Do not add dependencies, caches, or external services without asking.

## Invariants

- Money is `int64` Toman. Never use floats.
- Change order status only through `order.Service`, using `UPDATE ... WHERE id = ? AND status = ?`. Zero affected rows means stop.
- Provisioning is idempotent: derive the panel client identifier from the order ID and look it up before creating. A timeout does not mean the request failed.
- A paid order is never discarded. If provisioning fails, keep it retryable.
- Never call the panel or Telegram inside a DB transaction.
- Treat callback data as untrusted: verify that the sender owns the record or is an admin.
- Never log tokens or config/subscription links.

## Telegram UI

- Do not use emojis anywhere unless the user asks.
- Use plain text in Rich Messages; do not add headings or other rich blocks unless the user asks.
- Place buttons at the bottom after a divider separator, with normal left alignment and no centering.
- Do not use button colors, themes, or styles unless the user asks.

## Sources of truth

- 3x-ui API: use `docs/3xui-api.md`, not memory. Tests use `xui.Fake`, never a real panel.
- Never edit `internal/*/db/`. Edit `queries.sql`, then run `make gen`.
- Never edit an existing migration. Add a new one.
- User-facing text is Persian and lives in `internal/telegram/ui/texts.go`.