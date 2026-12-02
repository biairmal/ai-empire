# 19: Deploy to VPS and laptop

**What to build:** AI Empire runs on the VPS over Tailscale with daily backups, the laptop joins as a second machine, and every phase-1 done-when check passes from a phone.

**Blocked by:** 09, 13, 14, 17, 18

**Status:** ready-for-agent

- [ ] Caddy listens on the Tailscale address only; nothing is published on the public interface
- [ ] The backup service takes a daily `pg_dump` kept 14 days, and a restore is tried once
- [ ] The machine agent runs as a system service on the VPS and in WSL2 with Docker Engine on the laptop
- [ ] The gVisor test with the Go and bun builds is recorded, and the per-machine setting stays off unless it passes
- [ ] One trace follows a claim from the machine agent through the API to SQL
- [ ] Done when, all from a phone: a task yields a passing PR; a mid-task restart loses nothing; two tasks on one repository of an API-key project run side by side, while a second task on a subscription credential waits; a dependent task starts only after the other's PR merges; an off-list host is refused and shown
