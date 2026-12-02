# AGENTS.md

## Agent skills

### Issue tracker

Issues live as local markdown files under `.scratch/<feature>/`. See `docs/agents/issue-tracker.md`.

### Triage labels

Default five-role vocabulary (`needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`), recorded as a `Status:` line in each issue file. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: one `CONTEXT.md` and `docs/adr/` at the repo root. See `docs/agents/domain.md`.

## Project docs

- Product requirements: `docs/product.md`. Phase specs and tickets: `.scratch/<phase>/`.

## Building blocks

AI Empire is built on the owner's own repositories. Read a block's `AGENTS.md` and `CONTRIBUTING.md` before copying from it or changing code that uses it. Start from `main` unless a ticket says otherwise.

| Block | Kind | Local checkout | GitHub |
|---|---|---|---|
| go-service-template | Template for `server/` | `D:/Development/Personal/Projects/Go Starter/go-service-template` | `biairmal/go-service-template` |
| web-starter | Template for `web/` (Next.js, bun) | `D:/Development/Personal/Projects/Go Starter/web-starter` | `biairmal/web-starter` |
| go-sdk | Go library (v0.6.0) | `D:/Development/Personal/Projects/Go Starter/go-sdk` | `biairmal/go-sdk` |
| go-identity | Sign-in service | `D:/Development/Personal/Projects/Go Starter/go-identity` | `biairmal/go-identity` |

Treat these checkouts as read-only: never edit, commit or switch branches in them from this repo's work. Changes to a block are made in that block's own repository.
