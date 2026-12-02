# 12: Claude Code developer run

**What to build:** A real task produces a passing branch: the Claude Code worker runs headless in the container with a full brief, and the run's tokens and cost appear on the task page.

**Blocked by:** 11, 05

**Status:** ready-for-agent

- [ ] The runtime adapter interface (`Name`, `Available`, `Run`) with the Claude Code implementation: headless, brief on stdin, streaming JSON, permission prompts off, never `--bare`, env var matching the credential kind
- [ ] The brief holds the task text, pointers to the repository's `AGENTS.md` and `CONTRIBUTING.md`, the check command, sibling paths, owner note and earlier failure output
- [ ] A `.empire/blocked.md` left by the worker moves the task to blocked with its reason, without using an attempt
- [ ] The gateway's OpenTelemetry collector records tokens and estimated cost on the run, falling back to the stream; the export interval is short enough for brief runs
- [ ] One live smoke run with a real credential produces a passing branch (not in CI); the verified CLI version is pinned in the stack images
