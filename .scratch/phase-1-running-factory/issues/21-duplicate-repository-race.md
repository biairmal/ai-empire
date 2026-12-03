# 21: Clear error when the same repository is added twice at once

**What to build:** Two simultaneous adds of the same clone URL to one project currently return a 500: the duplicate check runs before the access check and outside the insert's transaction, so the second insert hits `UNIQUE (project_id, clone_url)`. Map that unique violation to the same 400 on `clone_url` ("this project already has this repository").

**Blocked by:** 04

**Status:** needs-triage

- [ ] A unique violation on `repository (project_id, clone_url)` returns 400 with the message on `clone_url`, not 500
- [ ] An S1 test covers it
