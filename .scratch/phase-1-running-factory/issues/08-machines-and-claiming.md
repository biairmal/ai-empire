# 08: Machines and claiming, with a fake runtime

**What to build:** The owner creates a machine, sees its token once with the install command, and starts the machine agent. The machine agent registers, heartbeats and claims tasks, running a fake runtime that only sleeps. Leases, the reaper and parallel limits keep work safe.

**Blocked by:** 07

**Status:** ready-for-agent

- [ ] Machine tokens are stored hashed, can be rotated and revoked, and cannot call owner routes
- [ ] The claim runs in one transaction: limit check, queued agent-held tasks with dependencies done and a matching stack image, priority then age, `SKIP LOCKED`, lease, attempt increment, audit
- [ ] Parallel limit is `min(web value, reported hard maximum)`; zero pauses; lowering never stops running tasks
- [ ] Leases renew every 15 s and expire after 90 s; the scheduler reaps every 30 s, requeuing, or failing once the project's attempt limit is reached
- [ ] A queued task with dependencies done that no online machine can take shows why (for example, no machine has its stack image) on its card and task page (EX-12)
- [ ] On re-registration the machine agent reports running tasks and the server renews or orders a stop
- [ ] The machine agent calls the API through go-sdk's traced HTTP client
- [ ] The Machines page shows online state, running tasks, hard maximum (read-only) and an editable limit
- [ ] S1 tests: concurrent claimers never take the same task, the limit holds, an expired lease requeues
