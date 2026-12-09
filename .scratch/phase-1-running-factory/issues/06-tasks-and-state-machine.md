# 06: Tasks and the state machine

**What to build:** The owner creates a task (project, repository, title, brief, priority), starts it, moves it back and cancels it, and sees it move across the board's five columns. Every status change goes through one transition function and is audited.

**Blocked by:** 04

**Status:** ready-for-agent

- [x] The transition function implements the spec's full table and rejects every other pair
- [x] S3: a table-driven test proves every allowed transition succeeds and every other pair is refused
- [x] Owner actions start, unstart and cancel work through the API and the UI; illegal ones return a clear error
- [x] The board shows backlog, queued, in progress, waiting for you and done, per project and across projects; one column with a status switcher on a phone; start and move-back by button or drag
- [x] A basic task page shows status, brief and the actions allowed now; AI-written text is rendered without raw HTML
- [x] The audit list for a task shows every change with actor and time; audit rows cannot be altered
