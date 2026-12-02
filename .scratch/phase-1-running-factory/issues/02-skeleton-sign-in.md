# 02: Skeleton you can sign in to

**What to build:** The owner runs one command, signs in through go-identity in the browser, and sees an empty board. The repository holds a `server` Go module started from go-service-template `main` and a `web` app on bun started from web-starter, with the template conventions intact.

**Blocked by:** 01

**Status:** resolved

- [x] Compose starts postgres (localhost only), migrate, identity (single-tenant), api (`serve`), scheduler, web and caddy
- [x] The server binary has `serve`, `scheduler` and `migrate` modes; the template's tracing is kept as shipped
- [x] Owner routes require the `empire:manage` permission; the owner signs in with web-starter's screens unchanged and lands on an empty board
- [x] `web` generates its API types from the server's own swagger output
- [x] A root check target runs both folders' checks and passes; the architecture test passes
- [x] CI runs one job per folder with path filters, plus the PR conventions check, gitleaks and semgrep

**Done in** `4c67048` (server from go-service-template `16094fa`, web from web-starter `f023204`). Verified: `make up` starts every service healthy; a scripted sign-in through Caddy and the BFF goes owner → forced password change → board with five empty columns; `/v1/board` without a token is 401. Not verified in a real browser (the browser pane does not trust Caddy's local CA), nor at phone width.

**Follow-ups for the blocks:** go-identity puts `perms: null` in a password-change token under `roles_and_permissions` claims, and web-starter's claim schema rejected it; `web/` accepts it now (`src/lib/session/cookies.ts`), the real fix belongs upstream.
