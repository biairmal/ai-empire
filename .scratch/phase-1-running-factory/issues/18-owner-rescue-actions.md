# 18: Owner rescue actions

**What to build:** On a blocked or failed task the owner resumes with a note, takes over and finishes by hand, or cancels; a task the owner finished goes through checks, review and the merge gate as usual.

**Blocked by:** 16

**Status:** ready-for-agent

- [ ] Resume adds the owner's note to the brief and requeues the task
- [ ] Take over moves the task to backlog held by the owner; it is never claimed for a developer run
- [ ] Mark ready queues it with run mode `check_only`, so a machine runs check, review and publish only
- [ ] Blocked tasks are never requeued automatically
- [ ] S1 tests cover each action; the task page offers only the actions allowed now
