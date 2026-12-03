# 20: Re-check a repository's access after the token changes

**What to build:** A `check-access` route for an existing repository (the spec's owner routes line: "repositories (with check-access)"), and a button for it in the Repositories dialog, so the owner can confirm a repository is still reachable after replacing the project's GitHub token. Today the access check runs only when a repository is added.

**Blocked by:** 04

**Status:** needs-triage

- [ ] `POST /v1/repositories/{id}/check-access` runs the same `git-receive-pack` probe with the project's current token and answers pass or `ACCESS_CHECK_FAILED` with the reason
- [ ] The Repositories dialog offers the check per repository and shows the result
- [ ] S1 tests cover pass and fail against the fake
