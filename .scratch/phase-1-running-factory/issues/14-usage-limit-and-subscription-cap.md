# 14: Usage limit and the one-worker cap

**What to build:** Hitting the subscription's usage limit never marks work failed, and a subscription credential never runs more than one worker at a time (ADR 0003).

**Blocked by:** 12

**Status:** ready-for-agent

- [ ] A run whose result is `Limited` requeues the task and gives back its attempt
- [ ] Claiming pauses for that credential until the reported reset time
- [ ] The claim query skips tasks whose model credential is paused or already at its running cap
- [ ] S1 tests cover the pause and the cap; S2 covers the fake runtime reporting a limit
