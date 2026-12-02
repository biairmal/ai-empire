# 11: Allowlist gateway sidecar

**What to build:** A task container can reach only allowlisted hosts, and every refused host shows on the task page.

**Blocked by:** 10

**Status:** ready-for-agent

- [ ] Each task gets a gateway sidecar from the machine agent's binary on the task's internal network (ADR 0001); the task container has no other route out
- [ ] The proxy permits the stack's list plus project additions: model provider API; Go module proxy and checksum DB; bun and the npm registry; GitHub for public dependencies
- [ ] Refused hosts are reported as JSON lines, counted, and shown on the task page
- [ ] S2 test: an off-list host is refused and reported; go and bun installs succeed through the proxy
