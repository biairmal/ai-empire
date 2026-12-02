# 13: Saved progress and restart recovery

**What to build:** Restarting a machine in the middle of a task loses nothing: the next attempt, on any machine, continues from the saved branch.

**Blocked by:** 12

**Status:** ready-for-agent

- [ ] The machine agent commits and pushes work in progress every 5 minutes and whenever a run ends, for any reason
- [ ] On a server stop order the machine agent stops the container and saves progress
- [ ] The checkout is kept until the task is done or cancelled
- [ ] Demonstrated: kill the machine agent mid-run, restart it, and the task continues from the saved commit
