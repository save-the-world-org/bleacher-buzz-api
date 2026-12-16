# AGENTS.md: bleacher-buzz-api

This file stays at the repo root and stays short. Every agent reads it: Claude
Code through `CLAUDE.md`, which imports it, Codex directly, and Infrared's runner
because its prompt says to. The rules for working here are in `CLAUDE.md`; this
file is the map.

## Where things are

Paths are declared once, in `.infrared/harness.json`. Resolve one rather than
typing it: `node .infrared/bin/infrared-harness.mjs path <key>`.

| Key | What it holds | When you read it |
|-----|---------------|------------------|
| `mission` | what this repo is, what is next, how you would know it worked | first, every session |
| `progress` | done, learned, next: append-only and dated | every session; append before you finish |
| `decisions` | the decisions this repo was built on, newest first, each with its why | before proposing something they settle |
| `goldenRules` | the rules a reviewer checks first, each with its source | before the first commit |

The code:

| Path | What it is |
|------|------------|
| `cmd/bleacher-buzz-api/` | the command: its configuration, what it refuses to start on, and the memory limit |
| `internal/server/` | the routes (`server.go`); the passcode roles, the parent's redaction and the nameless safety notes (`auth.go`); Google sign-in for admins (`oidc.go`) |
| `internal/store/` | the data as JSON files in `DATA_DIR`: the roster and its first start on the sample (`roster.go`), the snack board (`snacks.go`), the atomic write (`store.go`); and the admin allowlist from the secret variables (`admins.go`) |
| `internal/roster/` | the domain types: the roster, its team and players, the snack board, the allowlist; and the invented sample team (`sample.go`) |
| `project.toml`, `Procfile` | how Infrared's kpack builds the image and starts it |

The web app that serves every page and proxies `/api/*` here is
[save-the-world-org/bleacher-buzz](https://github.com/save-the-world-org/bleacher-buzz);
the two are one Product, released together as one umbrella chart.

## The gate

`make verify` runs `go build` and `go vet`, golangci-lint, a check that
`project.toml` leaves `.git` in the build, the Go tests, the harness and
govulncheck. The manifest's `verify.layers` splits it into steps,
each with what to do when it fails. The tests need no cluster and no network:
the store's run in a temporary directory.

## How a change lands

Through a pull request (the manifest's `delivery.mode` is `pull-request`): on a
branch of its own, run the gate and read its output, `git status`, stage by
path, one conventional commit per change, rebase on `origin/main`, push the
branch and open a pull request; never a commit or a push on `main`. A merge is
built by Infrared, and a deployment of the Product Bleacher Buzz ships it with
the web app.

Inside an Infrared run there is no git: the workspace is a plain copy and the
runner commits for you. Skip the git steps and run the gate.

## Done means

- `make verify` passes, judged by its own exit code (never through `tail` or
  `grep`), and you have read its output.
- Every behaviour change ships a test that fails without it.
- `progress` has an entry.

## Never

| Never | Why |
|-------|-----|
| a real child, family, coach, team, league, field or address in this repo: code, tests, docs or commit messages | the repo is public and the app holds children's medical details; test data is invented, on `example.com` addresses and 555 numbers |
| a default passcode, or any passcode or secret in a file | the code is public: each environment sets its own as secret variables |
| a Kubernetes client, or anything that needs a service account token | Infrared runs tenant pods without one; the data lives on the api's volume |
| `git push --force`, delete `main`, `--no-verify`, `git reset --hard`, `git clean -f`, `rm -rf` | it destroys work nobody can get back; `.claude/hooks/guard.mjs` refuses these and says what to do instead |
| `git add -A`, `git add .`, `git commit -a` | stage by path: another session's change is not yours to commit |
| edit a file under `.infrared/bin/`, `.infrared/scripts/` or `.claude/` | they are vendored from the harness template at the version in the manifest, and `make harness` fails on a hand edit |
