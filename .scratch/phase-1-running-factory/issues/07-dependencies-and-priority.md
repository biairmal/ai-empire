# 07: Dependencies and priority

**What to build:** The owner sets which tasks a task depends on. A queued task waits until every dependency is done, automatic projects queue tasks on creation, and queued tasks are ordered by priority then age.

**Blocked by:** 06

**Status:** ready-for-agent

- [ ] Dependency cycles and dependencies across clients are rejected
- [ ] A task on an automatic project is queued on creation and still waits for its dependencies
- [ ] The task page and card show which dependencies a queued task is waiting on
- [ ] S1 tests cover cycles, cross-client refusal and automatic start
