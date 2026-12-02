# 02: Skeleton you can sign in to

**What to build:** The owner runs one command, signs in through go-identity in the browser, and sees an empty board. The repository holds a `server` Go module started from go-service-template `main` and a `web` app on bun started from web-starter, with the template conventions intact.

**Blocked by:** 01

**Status:** ready-for-agent

- [ ] Compose starts postgres (localhost only), migrate, identity (single-tenant), api (`serve`), scheduler, web and caddy
- [ ] The server binary has `serve`, `scheduler` and `migrate` modes; the template's tracing is kept as shipped
- [ ] Owner routes require the `empire:manage` permission; the owner signs in with web-starter's screens unchanged and lands on an empty board
- [ ] `web` generates its API types from the server's own swagger output
- [ ] A root check target runs both folders' checks and passes; the architecture test passes
- [ ] CI runs one job per folder with path filters, plus the PR conventions check, gitleaks and semgrep
