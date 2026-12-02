# 09: Live task log

**What to build:** While a task runs, the owner watches its log live on the task page and can read past runs' logs.

**Blocked by:** 08

**Status:** ready-for-agent

- [ ] The machine agent streams log batches; credential values are scrubbed before sending
- [ ] The task page streams the log over server-sent events through the BFF
- [ ] Logs older than 30 days are pruned by the scheduler
- [ ] S1 covers append and read; S2 covers scrubbing
