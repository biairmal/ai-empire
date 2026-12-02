# AI Empire

A self-hosted factory where AI workers do coding tasks for the owner, reached over Tailscale. Requirements are in
[docs/product.md](docs/product.md), terms in [CONTEXT.md](CONTEXT.md), phase specs and tickets in `.scratch/`.

| Folder | What | Started from |
|---|---|---|
| [`server/`](server) | Go API, scheduler and migrations (`serve`, `scheduler`, `migrate`) | go-service-template `main` at `16094fa` |
| [`web/`](web) | Next.js app on bun, the owner's screens | web-starter `main` at `f023204` |
| [`deploy/`](deploy) | The one Compose stack: Postgres, migrate, identity, api, scheduler, web, Caddy, backup | |

Each folder keeps its template's conventions; read its `AGENTS.md` before changing it.

## Run

Needs Docker and bash (Git Bash on Windows).

```sh
make up
```

The first run writes `deploy/.env` with fresh secrets and the owner's account (`OWNER_EMAIL`, `OWNER_PASSWORD`),
builds the images (go-identity from its GitHub repository at a pinned commit) and starts everything. Open
https://localhost (Caddy's local certificate), sign in as the owner, set a new password, and the board opens.

On a VPS, edit `deploy/.env` before the first `make up`: `BIND_ADDR` to the machine's Tailscale address (Caddy listens
only there), `DOMAIN` and `OWNER_EMAIL`. Hardening for production is the deploy ticket's work.

## Check

```sh
make check    # server: make check; web: bun run check
```

CI (`.github/workflows`) runs one job per folder when that folder changes, the PR conventions check, gitleaks and
semgrep.
