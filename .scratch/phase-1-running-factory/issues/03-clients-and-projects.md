# 03: Clients and projects

**What to build:** On the Projects page the owner creates and edits clients and projects. A project may have no client (personal) and sets its start mode (automatic or manual) and whether merges require approval.

**Blocked by:** 02

**Status:** ready-for-agent

- [ ] Owner API creates, lists, reads and edits clients and projects, with `If-Match` on edits
- [ ] Every change writes an audit event with the owner as actor, in the same transaction
- [ ] The Projects page works at phone and desktop widths
- [ ] S1 tests cover create, edit, optimistic-lock conflict and audit
