# 04: Repositories with GitHub token and access check

**What to build:** The owner stores a project's fine-grained GitHub token and registers repositories (clone URL, default branch, stack, optional check command override). Adding a repository runs an access check that passes or fails clearly.

**Blocked by:** 03

**Status:** ready-for-agent

- [ ] Credential values are encrypted at rest with a key from the server environment and never returned by any owner route
- [ ] The UI shows only the last four characters and expiry, and warns 14 days before a GitHub token expires
- [ ] The access check is a smart-HTTP `info/refs` request with the project token; the server needs no git binary
- [ ] A bad token or URL shows a clear error on the Projects page
- [ ] S1 tests cover encryption round-trip, value never returned, and access check pass/fail against a fake
