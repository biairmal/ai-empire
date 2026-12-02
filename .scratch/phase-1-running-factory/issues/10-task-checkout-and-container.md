# 10: Task checkout and container

**What to build:** A claimed task gets its own checkout and container. The worker's checkout is writable, the project's other repositories are readable but not writable, and the repository's check command runs inside the container, with failures fed back.

**Blocked by:** 08

**Status:** ready-for-agent

- [ ] One bare mirror per repository; the task checkout is `git clone --local` from it (ADR 0002) on branch `ai/task-<first 8 hex>`, from the remote branch if it exists
- [ ] Sibling repositories of the same project are mounted read-only at their default branch; other projects are never mounted
- [ ] Go service and Next.js web (bun) stack images are built from recipes, tagged by recipe hash and rebuilt on change; the machine agent reports them on registration
- [ ] Containers run non-root, all capabilities dropped, read-only root except work and caches, CPU/memory/process limits, 60-minute run limit
- [ ] A failing check feeds output back to a new run, up to 3 times per attempt
- [ ] S2 tests: the check runs, a sibling write fails, the check-retry limit holds
