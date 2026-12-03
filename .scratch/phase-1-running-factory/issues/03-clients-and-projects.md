# 03: Clients and projects

**What to build:** On the Projects page the owner creates and edits clients and projects. A project may have no client (personal) and sets its start mode (automatic or manual) whether merges require approval, and its attempt limit (default 3).

**Blocked by:** 02

**Status:** resolved

- [x] Owner API creates, lists, reads and edits clients and projects, with `If-Match` on edits
- [x] A project's attempt limit defaults to 3 and must be at least 1 (ST-4)
- [x] Every change writes an audit event with the owner as actor, in the same transaction
- [x] The Projects page works at phone and desktop widths
- [x] S1 tests cover create, edit, optimistic-lock conflict and audit

**Done.** Server: `project` module (`/v1/clients`, `/v1/projects`: create, list, read, PATCH with `If-Match`), `audit_event` (append-only by trigger) written through `internal/platform/audit` in the change's transaction. Web: `/projects` page with dialogs, conflict banner and phone cards. Verified: S1 tests in `server/internal/module/project` against Testcontainers Postgres; `go test ./...` with integration; `bun run check`; `e2e:mock` (153 passed, including 6 new projects tests with axe and a 375px no-overflow check); screenshots at 1280px and 375px looked at. Not verified: the page in the real Compose stack. Decisions (defaults, fixed client, no delete) are in `server/docs/DECISIONS.md`.

**Closed 2026-12-03:** `make check` failed at `govulncheck` on GO-2026-6859 in the local Go 1.27.3 standard library; on Go 1.27.4 it reports no vulnerabilities. No code change was needed.
