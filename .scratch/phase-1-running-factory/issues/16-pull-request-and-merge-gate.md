# 16: Pull request and merge gate

**What to build:** A reviewed task becomes a pull request on GitHub. The owner approves in the app or merges on GitHub, the task becomes done, and tasks that depend on it are released.

**Blocked by:** 15

**Status:** ready-for-agent

- [ ] The machine agent pushes and opens one PR per task, titled in the repository's PR convention, with a body following its PR template (task link, summary, review result, open findings) (ADR 0004)
- [ ] The scheduler polls each open PR every 60 s for checks, merge and close
- [ ] Passing checks with approval required (or open findings) move the task to awaiting merge
- [ ] The Approvals page lists those tasks; approve makes the server squash-merge; request changes requeues with the comment in the brief
- [ ] A merge on GitHub is detected and recorded as an owner approval
- [ ] S1 tests with a fake GitHub cover both approval routes and dependents being released
