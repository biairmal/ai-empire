# 17: The rest of the GitHub paths

**What to build:** Projects that need no approval merge on their own, and every GitHub failure path returns the task to a worker or to the owner instead of stalling.

**Blocked by:** 16

**Status:** ready-for-agent

- [ ] With no approval required and no open findings, the server squash-merges once checks pass
- [ ] Failing GitHub checks requeue the task with the failing job's log tail added to the brief, using an attempt
- [ ] A merge conflict requeues the task with a rebase instruction, using an attempt
- [ ] A PR closed without merging moves the task to blocked with that reason
- [ ] The gitleaks and semgrep workflow ships as a shared stack file and the developer prompt tells a scaffold task to add it
- [ ] S1 tests with a fake GitHub cover each path
