---
name: git-flow
description: Branching, commits, pull requests, and releases for this repository. Use before creating a branch, committing, pushing, opening a PR, resolving conflicts, or tagging, even if the request is only "commit this" or "ship it".
---

# Git flow

`main` is always deployable. All work happens on short-lived branches. There is no `develop` branch.

## Branch
- One task per branch, from an up-to-date `main`: `feat/<slug>`, `fix/<slug>`, `chore/<slug>`.
- Agents working in parallel each use their own `git worktree`.

```sh
git fetch origin
git switch -c feat/renew-plan origin/main
```

## Commit
- Conventional Commits, with the package as scope: `fix(order): retry provisioning after timeout`.
- One logical change per commit. Generated code goes in the same commit as its source.
- `make check` passes before each commit. Never use `--no-verify`.
- Stage files by name and read `git diff --staged`. `git add -A` can pick up `.env` or the database.
- Leave changes you did not make untouched, and mention them.

## Pull request
1. `git fetch origin && git rebase origin/main`
2. `make check`
3. `git push -u origin HEAD`

`gh` is not installed. Do not install it or call the GitHub API. A human opens the PR in the browser, so end your report with:

- The PR link. GitHub usually prints it on the first push. Otherwise build it as `https://github.com/<owner>/<repo>/compare/main...<branch>?expand=1`, taking owner and repo from `git remote get-url origin`.
- A title in the commit format.
- A body in a Markdown code block, ready to paste: what and why, how it was verified, and risks (migrations, money, order states).

A human reviews the PR.

## Merge approval
- After completing each feature, ask the user explicitly for approval before merging its branch.
- Do not merge without a fresh confirmation after the feature is done. Approval of a plan or an earlier general instruction is not merge approval.
- If the user has not confirmed, leave the branch open and mention in the handoff that merge approval is pending.

## Migrations
If `main` gained a migration newer than your unmerged one, rename yours with a newer timestamp. Otherwise goose rejects it as out of order.

## Destructive commands
- Never push to `main`, and never force-push it.
- On your own task branch, only `git push --force-with-lease` is allowed, after a rebase.
- Ask before `reset --hard`, `clean`, discarding changes, or deleting a branch.

## Release (only when a human asks)
- Tag `main` with SemVer: `git tag -a v1.2.0 -m "v1.2.0"`, then push the tag.
- A hotfix is a normal `fix/` branch followed by a patch tag.
- Before deploying migrations, back up with `sqlite3 bot.db ".backup 'bot.bak.db'"`. Copying the file alone is unsafe in WAL mode.
- Keep migrations backward compatible (do not drop or rename in the same release), so the previous binary still runs after a rollback.