# 15: Reviewer run

**What to build:** After checks pass, a reviewer worker reads the change and its findings go back to the developer, so obvious problems are fixed before the owner sees them.

**Blocked by:** 12

**Status:** ready-for-agent

- [ ] The reviewer runs in a second container with the checkout read-only, given the brief and the diff, and returns a JSON verdict and findings
- [ ] Findings feed a new developer run, up to 2 rounds; then the task moves on with findings recorded
- [ ] S2 tests cover pass, findings fixed, and rounds exhausted
