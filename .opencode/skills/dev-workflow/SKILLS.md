---
name: dev-workflow
description: Process for changing code in this repository. Use for every feature, bug fix, or refactor, including small ones, before editing any file.
---

# Development workflow

Project rules live in `AGENTS.md`. This file only covers the order of work.

## 1. Understand
- State the acceptance criteria in one to three lines.
- Read the affected package and the closest existing implementation, and follow its pattern.
- Ask when the answer changes money or user-visible behavior. Otherwise decide and state the assumption.

## 2. Plan risky changes
Risky means money, order states, migrations, `internal/xui/`, permissions, or a new dependency.
For these, write the goal, files to touch, schema changes, failure cases, and open questions, then wait for approval.
For everything else, proceed.

## 3. Implement
Create the task branch first (see the `git-flow` skill). Then work from the inside out, skipping steps that do not apply:

1. Migration and `queries.sql`, then `make gen`
2. Service and its tests
3. `xui` adapter and its fake
4. Telegram handler and texts
5. Wiring in `internal/app/`

For an important logic bug, start with a focused test that fails because of it. Do not force this for UI, Telegram transport, config, or wiring fixes.

## 4. Test selectively
Tests are for important behavior and regressions, not for coverage of every layer.

Write unit tests for:
- money and order state calculations
- provisioning idempotency, retries, timeouts, and failure handling
- migrations and important data constraints
- security-sensitive behavior such as authorization and ownership checks
- non-trivial pure logic where a regression would be costly

Do not write tests for:
- Telegram transport, handlers, callbacks, menus, button payloads, or command wiring
- config parsing and simple validation
- thin constructors, getters, adapters, or wiring
- network behavior or fake API scaffolding added only for coverage

When a test is needed:
- Service tests use a real SQLite database in `t.TempDir()` and `xui.Fake`.
- Money or provisioning changes must cover: the same request twice, a panel error, and a timeout after the client was already created.
- Keep tests small, deterministic, and table-driven where it helps.

## 5. Verify
- Run `make check`.
- Do not skip or weaken important tests, or add `//nolint`, to get a pass. That hides the problem. Tests for low-value areas or removed behavior may be deleted intentionally.
- If it still fails after three different fixes, stop and report what you tried.

## 6. Review and hand off
- Read the full diff against the invariants in `AGENTS.md`.
- Remove changes the task did not ask for.
- Commit, push, and hand over the PR link using the `git-flow` skill.
- Report what changed, how it was verified, what was not verified, and your assumptions.