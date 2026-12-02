# Phase 1: The running factory

Status: ready-for-agent

Builds phase 1 of [docs/product.md](../../docs/product.md). Terms as in [CONTEXT.md](../../CONTEXT.md). Respects ADRs 0001–0005.

## Problem Statement

The owner runs personal and client projects alone and wants AI workers to do coding work while they are away. Today every change needs the owner at a keyboard driving an AI session by hand: they cannot hand off a task from a phone, cannot run several tasks in parallel safely, lose work when a machine restarts, and have no single place to see what is running, what it cost, and what is waiting for them. Running an AI with shell access next to their GitHub token and other clients' code is also unsafe.

## Solution

A self-hosted AI Empire that the owner reaches over Tailscale from a phone or laptop. The owner registers clients, projects and repositories with their credentials, writes tasks by hand with priority and dependencies, and releases them. Machine agents on the VPS and the laptop claim tasks, run each worker in its own locked-down container with only its project's code, check and review the result, and open a pull request on GitHub. The owner approves at the merge gate (or the server merges when the project needs no approval). Everything lives in the database, so a crashed machine or a restart loses nothing and the task continues from its saved branch. A board and task page show what is happening, what it cost, and what is waiting for the owner.

## User Stories

### Sign-in and access

1. As the owner, I want to sign in through go-identity with web-starter's sign-in screens, so that only I can use AI Empire.
2. As the owner, I want the app reachable only over Tailscale, so that it is never exposed on the public internet.
3. As the owner, I want every page to work at phone width, so that I can hand off and approve work from my phone.
4. As the owner, I want every action I take recorded with me as the actor, so that teammates can be added later without data changes.

### Clients, projects and repositories

5. As the owner, I want to create clients, so that client work is grouped and kept apart.
6. As the owner, I want to create projects with or without a client, so that personal and client work share one tool.
7. As the owner, I want to set a project's start mode to automatic or manual, so that I choose whether tasks wait in the backlog.
8. As the owner, I want to set whether a project's merges require my approval, so that I control risk per project.
9. As the owner, I want to register a repository with its clone URL, default branch and stack, so that tasks can target it.
10. As the owner, I want to override a repository's check command, so that unusual repositories still run their checks.
11. As the owner, I want adding a repository to run an access check with the project's GitHub token, so that I learn immediately if the token cannot reach it.
12. As the owner, I want a clear error when the access check fails, so that I can fix the token or URL.

### Credentials

13. As the owner, I want to store a fine-grained GitHub token per project, so that each project only reaches its own repositories.
14. As the owner, I want to store a model credential per project, either a subscription token or an API key, so that workers can run.
15. As the owner, I want credential values encrypted at rest and never returned by the API, so that a leaked database or browser cannot expose them.
16. As the owner, I want to see only the last four characters and the expiry of a credential, so that I can recognise it without revealing it.
17. As the owner, I want a warning 14 days before a GitHub token expires, so that tasks do not start failing unexpectedly.
18. As the owner, I want a subscription credential refused on any project that has a client, so that client work always runs on an API key.
19. As the owner, I want at most one worker at a time running on a subscription credential, so that my personal account stays within ordinary individual use.

### Tasks

20. As the owner, I want to create a task with a project, repository, title, brief and priority, so that I can hand off work.
21. As the owner, I want to set which tasks a task depends on, so that it never runs before the code it needs is merged.
22. As the owner, I want dependency cycles and dependencies across clients rejected, so that the queue cannot deadlock or leak between clients.
23. As the owner, I want tasks on an automatic project to be queued on creation, so that work starts without me.
24. As the owner, I want to start a backlog task or move a queued task back to the backlog, so that I control what runs on manual projects.
25. As the owner, I want a queued task to wait until every dependency is done (merged), so that dependent work reads merged code.
26. As the owner, I want queued tasks ordered by priority then age, so that important work goes first.
27. As the owner, I want illegal status changes refused, so that a task can never jump to a state that skips a check or gate.
28. As the owner, I want every status change recorded in an unalterable audit log with actor and time, so that I can see exactly what happened.

### Machines and claiming

29. As the owner, I want to create a machine and see its token once with the command to install the machine agent, so that adding a machine is quick.
30. As the owner, I want to rotate or revoke a machine token, so that a lost laptop cannot take work.
31. As the owner, I want to set each machine's parallel limit up to the hard maximum it reports, so that I control load without being able to overload it.
32. As the owner, I want a limit of zero to pause a machine, so that I can stop new work on it.
33. As the owner, I want lowering a limit to never stop running tasks, so that no work is lost.
34. As the owner, I want a machine to claim only tasks whose stack image it has, and a queued task that no online machine can run to show why on its card and task page, so that tasks do not fail for missing tools and I know what to fix.
35. As the owner, I want two machines to never claim the same task, so that work is never duplicated.
36. As the owner, I want to see each machine's online state, running tasks and limits, so that I know my capacity.
37. As the owner, I want a laptop behind home Wi-Fi to work as a machine, so that I can add capacity without opening ports.

### Isolation

38. As the owner, I want each task to run in its own container with only its own checkout writable, so that tasks cannot interfere with each other.
39. As the owner, I want the project's other repositories mounted read-only at their default branch, so that a frontend task can read the backend's API.
40. As the owner, I want repositories of other projects never mounted, so that client code never leaks.
41. As the owner, I want the container to reach only allowlisted hosts (model provider, the stack's package registries, GitHub for public dependencies, plus project additions), so that a misbehaving worker cannot exfiltrate code.
42. As the owner, I want refused hosts counted and shown on the task page, so that I can add a legitimate host to the allowlist.
43. As the owner, I want the GitHub token never inside a container, so that a prompt-injected worker cannot push elsewhere or leak it.
44. As the owner, I want containers to run as non-root with dropped capabilities, a read-only root filesystem, resource limits and a 60-minute run limit, so that AI-written commands are contained.
45. As the owner, I want credential values scrubbed from logs before they leave the machine, so that logs never expose secrets.
46. As the owner, I want to enable gVisor per machine once tested, so that I can add a second wall around workers.

### The task loop

47. As the owner, I want a worker to receive a brief with the task text, a pointer to the repository's AGENTS.md and CONTRIBUTING.md, the check command, sibling paths, any owner note and earlier failure output, so that it has everything it needs.
48. As the owner, I want the repository's check command run after the worker finishes and failures fed back up to three times per attempt, so that only passing code moves on.
49. As the owner, I want a reviewer worker to read the change read-only and return findings, fed back to the developer up to two rounds, so that obvious problems are fixed before I see them.
50. As the owner, I want findings left after two rounds written into the pull request and holding the merge, so that I decide on them.
51. As the owner, I want a worker that cannot continue for an outside reason to stop with a stated reason and the task to become blocked, so that it does not burn tokens guessing.
52. As the owner, I want progress pushed to the task branch every five minutes and when a run ends, so that the next attempt continues from saved work.
53. As the owner, I want to watch a task's log live, so that I can see what the worker is doing.
54. As the owner, I want tokens and estimated cost recorded per run, so that I know what each task costs.
55. As the owner, I want a run that hits the subscription usage limit to requeue the task without using an attempt and pause claiming on that credential until reset, so that limits never mark work failed.

### Pull requests and the merge gate

56. As the owner, I want the machine agent to open one pull request per task on branch `ai/task-<short id>`, titled in the repository's PR convention and filling its PR template with the task link, summary and review result, so that the repository's PR checks pass.
57. As the owner, I want the server to poll GitHub for check results, merges and closes, so that no inbound port is needed.
58. As the owner, I want failing GitHub checks to requeue the task with the failing log tail added to the brief, so that the worker fixes them.
59. As the owner, I want a merge conflict to requeue the task with an instruction to rebase, so that stale branches get fixed.
60. As the owner, I want a task with passing checks to wait for me when the project requires approval, so that nothing merges without me.
61. As the owner, I want to approve in the app or merge on GitHub and have both count, so that I can review wherever is convenient.
62. As the owner, I want to request changes with a comment that is added to the brief, so that the worker addresses my feedback.
63. As the owner, I want the server to squash-merge automatically when no approval is required and review left no findings, so that low-risk projects flow without me.
64. As the owner, I want a pull request closed without merging to block the task, so that I decide what happens next.
65. As the owner, I want security scanning (gitleaks, semgrep) available as a workflow a scaffold task adds to new repositories, so that leaked secrets and insecure code fail checks.

### Recovery and owner actions

66. As the owner, I want a task whose machine disappeared returned to the queue after its lease expires, so that work continues elsewhere.
67. As the owner, I want a task that used up its project's attempt limit (default three) to become failed and wait for me, so that a stuck task stops spending tokens.
68. As the owner, I want blocked tasks never restarted automatically, so that a worker never unblocks itself.
69. As the owner, I want to resume a blocked or failed task with a note added to its brief, so that I can steer the next attempt.
70. As the owner, I want to take over a task, finish it by hand on its branch, and mark it ready so that checks, review and the merge gate run as usual, so that I can rescue tasks myself.
71. As the owner, I want to cancel any task that is not done, so that I can drop work.
72. As the owner, I want failed and partial work kept until the task completes or is cancelled, so that I can inspect it.
73. As the owner, I want a restart of the server or a machine mid-task to lose nothing, so that I can reboot freely.

### Board and pages

74. As the owner, I want a board with backlog, queued, in progress, waiting for you and done columns, per project and across projects, so that I see all work at a glance.
75. As the owner, I want cards to show repository, priority, who holds the task and its age, so that I can triage quickly.
76. As the owner, I want to start and move back tasks by button or drag, but never approve by drag, so that approvals are deliberate.
77. As the owner, I want the board as one column with a status switcher on a phone, so that it is usable on a small screen.
78. As the owner, I want a task page with status, brief, branch, pull request link, check state, runs with tokens and cost, live log, refused hosts and the actions allowed now, so that I can act on a task from one place.
79. As the owner, I want an approvals page listing tasks awaiting merge with summary, review verdict and pull request link, so that I can clear my queue.
80. As the owner, I want AI-written text shown as plain text or sanitised Markdown with no raw HTML, so that worker output cannot run scripts in my browser.

### Deployment

81. As the owner, I want the whole stack started by one Compose file that works the same on a VPS and a laptop, so that I run it anywhere.
82. As the owner, I want a daily database backup kept 14 days, so that the only copy of my data is safe.
83. As the owner, I want stack images built from recipes and rebuilt when a recipe changes, so that workers always have the right tools.
84. As the owner, I want to follow a request from the machine agent through the API to SQL in one trace, so that I can debug claiming and leases.

## Implementation Decisions

### Repository and building blocks

- One `ai-empire` repository with a `server` Go module started from go-service-template `main` (after its P0 security fix is merged) on go-sdk v0.6.0, and a `web` Next.js app on bun started from web-starter. Template conventions carry over unchanged: handler, service and repository layers per module, no module importing another, ports wired in the app layer, the architecture test, and the template's check target as the gate.
- The `web` app generates its API types from the server's own swagger output, not a sibling template checkout.
- A root check target forwards to both folders. CI runs one job per folder with path filters, plus the templates' PR conventions check and gitleaks and semgrep.
- The template's OpenTelemetry tracing is kept as shipped. The machine agent calls the API through go-sdk's traced HTTP client.

### Processes

- One server binary with modes `serve` (the API), `scheduler` (expired leases, GitHub polling, outbox, log pruning) and `migrate`.
- A separate machine agent binary per machine, installed as a system service on the host (on the laptop, inside WSL2 with Docker Engine). It calls the server outbound only.
- go-identity in single-tenant mode issues owner tokens. One permission key, `empire:manage`, guards every owner route.

### Server modules

- `project` (clients, projects, repositories, access check), `credential`, `task` (tasks, dependencies, state machine), `machine` (registration, tokens, heartbeat, leases, claim), `run` (runs, logs, refused hosts), `github` (polling, merging, PR state), `audit`.
- The access check is a smart-HTTP `info/refs` request with the project's token, so the server needs no git binary.

### Data model

PostgreSQL schema `app`, alongside go-identity's own schema in the same database. Every table has the template's base columns; `tenant_id` is constant.

- `client`; `project` (client optional, start mode, merge approval required, max attempts with default 3, default model credential); `repository` (stack, default branch, check command override).
- `credential`: project, client or tenant scope. Tenant scope is only for `model_subscription`, so one subscription can serve every personal project; GitHub tokens and API keys are project or client scope. A project can use only its own credentials, its client's, or (with no client) a tenant subscription; kind `github_token`, `model_subscription` or `model_api_key`; encrypted value (AES-GCM via go-sdk crypto, key from server environment, not in the database); expiry. A `model_subscription` credential cannot be attached to a project with a client, and allows one running worker at a time.
- `task`: repository, title, brief (plain text in phase 1), status, priority, attempt count, held by (`agent` or `owner`), run mode (`full` or `check_only`), branch, blocked reason, owner note, nullable `source_item_id` and `workflow_run_id` for phase 2.
- `task_dependency`, `task_run` (role `developer`, `reviewer` or `check`; model; tokens; estimated cost; summary), `task_log` (chunks, pruned after 30 days), `pull_request`, `machine` (token hash, hard maximum, parallel limit, heartbeat, runtimes and stack images), `task_lease`, `approval`, `blocked_request`, `audit_event` (append-only by trigger), `outbox`.
- A state change and its audit event are written in one transaction.

### Task state machine

Statuses: `backlog`, `queued`, `running`, `checking`, `reviewing`, `pr_open`, `awaiting_merge`, `blocked`, `failed`, `done`, `cancelled`. Board columns are derived from status.

| From | Event | To |
|---|---|---|
| `backlog` | Owner starts, or project is automatic | `queued` |
| `backlog` (held by owner) | Owner marks ready | `queued` with run mode `check_only` |
| `queued` | Machine claims | `running` |
| `queued` | Owner moves back | `backlog` |
| `running` | Worker finishes | `checking` |
| `running` | Worker writes a blocker | `blocked` |
| `checking` | Check passes | `reviewing` |
| `checking` | Check fails, retries left | `running` |
| `reviewing` | Findings, rounds left | `running` |
| `reviewing` | Passes, or rounds used up | `pr_open` |
| `pr_open` | Checks pass, approval required or findings open | `awaiting_merge` |
| `pr_open` | Checks pass, no approval required, no findings | `done` after server merges |
| `pr_open` | Checks fail or conflict | `queued` with log tail or rebase instruction |
| `pr_open`, `awaiting_merge` | PR closed unmerged | `blocked` |
| `awaiting_merge` | Owner approves in app or merges on GitHub | `done` |
| `awaiting_merge` | Owner requests changes | `queued` with comment |
| any in-progress | Lease expires or run errors, attempts left | `queued` |
| any in-progress | Lease expires or run errors, none left | `failed` |
| `blocked`, `failed` | Owner resumes with note | `queued` |
| `blocked`, `failed`, `queued`, `backlog` | Owner takes over | `backlog`, held by owner |
| any but `done` | Owner cancels | `cancelled` |

- One transition function rejects anything not in this table.
- A task held by the owner is never claimed for a developer run.
- The attempt count goes up at claim; a run that ends at the usage limit gives it back. Limits: the project's max attempts (default 3), 3 check retries per attempt, 2 review rounds, 60 minutes per run.

### Scheduling

- The queue is the `task` table. Claim runs in one transaction: lock the machine row and count live leases against its parallel limit; select queued, agent-held tasks with all dependencies `done`, a stack image the machine has, and a model credential under its running cap and not paused; order by priority then age with `FOR UPDATE SKIP LOCKED`; insert the lease, set `running`, increment attempts, write the audit event.
- A queued task whose dependencies are done but that no online machine can take (no machine has its stack image) shows that reason on its card and task page (EX-12).
- Parallel limit stored is `min(web app value, reported hard maximum)`.
- Leases renew every 15 s and expire after 90 s; the scheduler reaps every 30 s. `pr_open` and `awaiting_merge` hold no lease.
- On re-registration the machine agent reports tasks still running; the server renews or orders a stop.

### Machine agent

- Keeps one bare mirror per repository. The task checkout is `git clone --local` from the mirror (ADR 0002), on branch `ai/task-<first 8 hex of task id>`, from the remote branch if it exists. Sibling repositories are cloned read-only at their default branch.
- Starts a gateway sidecar per task from its own binary, running the allowlist proxy and the OpenTelemetry collector, reporting refused hosts and telemetry as JSON lines (ADR 0001). The task container sits on an internal network that reaches only the sidecar.
- Developer run with the checkout read-write; check command in the same container; reviewer run in a second container with the checkout read-only, returning a JSON verdict and findings. A `.empire/blocked.md` file left by the worker means blocked.
- Commits and pushes progress every 5 minutes and when a run ends; opens the pull request through the GitHub API with a title in the repository's PR convention and a body following its PR template (ADR 0004).
- Streams log batches, scrubs credential values, renews leases, obeys stop orders. Keeps the checkout until the task is `done` or `cancelled`.
- Stack folders hold a recipe, check command and default allowlist. Go service: Go module proxy and checksum database. Next.js web: bun and the npm registry. Both: the model provider's API and GitHub for public dependencies. Images are tagged by recipe hash and rebuilt on change.
- The built-in developer and reviewer roles are two prompt files; phase 2 replaces them with profiles.

### Runtime adapter

- Interface: `Name`, `Available` (can this machine run it), `Run(job) → result`. A job carries the container, work dir, brief, model, read-only flag, credential and log writer. A result carries exit status, tokens in and out, estimated cost, summary and a `Limited` flag.
- Claude Code implementation runs headless with the brief on stdin and streaming JSON output, permission prompts off, never with `--bare`. It sets the environment variable matching the credential kind. Token and cost figures come from the OpenTelemetry collector when present, else from the stream. `Limited` is set from the rate-limit error and its reset time.

### GitHub

- One fine-grained token per project (contents and pull requests read-write, checks read). Used by the machine agent to fetch, push and open PRs, and by the server to poll and merge. Never placed in a container.
- The scheduler polls each open PR every 60 s. Merge method is squash. Both app approval and a GitHub merge record an approval with the owner as actor.
- The gitleaks and semgrep workflow ships as a shared stack file that the developer prompt tells a scaffold task to add.

### API

- Owner routes under `/v1` with go-identity tokens, following the template (`httpx.Handle`, response envelope, swag annotations, list queries, `If-Match` on edits): clients, projects, repositories (with check-access), credentials (never returning values), tasks (with dependencies and the actions start, unstart, resume, take-over, mark-ready, cancel), runs and logs (with a live log stream), approvals (approve, request changes), machines (with token rotation), board, audit.
- Machine agent routes under `/v1/agent` with the machine token: register, heartbeat, claim, task status, run open and close, log append, refused hosts. A route only accepts a task the calling machine holds a lease on. Credentials are returned only by claim.
- Shared wire types between server and machine agent live in one platform package; a shared GitHub REST client serves both.

### Web app

- web-starter conventions: server-side BFF holding the session and proxying `/v1` calls, generated API types only, TanStack Query hooks per feature, React Hook Form with Zod, `next-intl`, design-system components and tokens.
- Pages: sign-in (unchanged), board, new task, task, approvals, projects, machines. Board and lists refetch every 5 s; the task log streams over server-sent events through the BFF.

### Deployment

- Compose services: postgres (localhost only), migrate, identity, api (`serve`), scheduler, web, caddy (on the Tailscale address only, routing `/` to web and `/v1` to api), backup (daily, 14 days).
- Machine agent settings: server URL, machine token, hard maximum, workspace folder, container runtime.

## Testing Decisions

A good test drives the system from the outside through a public seam and asserts on observable results (responses, database rows visible through the API, audit events, files on a branch, requests the fake GitHub received), never on internal calls or private structure.

- **S1, the server's HTTP API against a real PostgreSQL.** Tests call owner routes as the owner and machine agent routes with a machine token, with GitHub replaced by a fake at the server's GitHub port. Covers projects and the access check, credential rules (encryption, never returned, subscription refused on client projects, one-worker cap), tasks and dependencies (cycles, cross-client), claiming (no double claim across concurrent claimers, limits, stack match, priority order), leases and the reaper, the usage-limit pause, polling, the merge gate and audit. Prior art: the template's handler and integration test pattern.
- **S2, the machine agent with a fake runtime and a fake server.** Real Docker runs the real task container, gateway sidecar and checkout; the runtime is a fake that scripts file edits, blocker files, failures and usage limits; the server and GitHub are fakes. Covers checkout and sibling mounts (siblings read-only), the allowlist (off-list host refused and reported), check and review loops and their limits, progress saves, PR title and body, log scrubbing, and stop orders.
- **S3, the task transition table**, table-driven: every allowed transition succeeds and every other pair is refused.
- The architecture test and the template's check target run in CI on every change.
- The web app is checked by hand in a real browser at phone and desktop widths. The real Claude Code adapter is verified by one live smoke run, not in CI.

## Out of Scope

Documents and items, workflows and stages, clarifying questions, editable profiles and rule layers, the code map and building-block registry, structured briefs and plan validation, budgets, push notifications, export, change requests, quick fix, onboarding, UI/UX prototypes, research and the second runtime adapter. Teammate accounts and public exposure. Merging or changing the building-block repositories, apart from the go-service-template security branch merge this phase depends on.

## Further Notes

- **Done when:** (1) from a phone on Tailscale the owner creates a task and receives a pull request that passes its checks; (2) restarting the machine mid-task loses nothing and the task continues from its saved branch; (3) two tasks on the same repository of a project using an API key run side by side without touching each other's files, while a second task on a subscription credential waits until the first ends; (4) a dependent task starts only after the other's pull request is merged; (5) a task container cannot reach a host off its allowlist, and the refusal shows on the task page.
- **Prerequisite:** go-service-template's `fix/security/TD-01-03-p0-tech-debt` branch merged into its `main` (a human task).
- **To verify during the build:** headless subscription sign-in in a container and the exact rate-limit fields in Claude Code's stream output; that Claude Code, Go and bun honour the proxy; that OpenTelemetry metrics flush before a short run exits (lower the export interval); go-identity single-tenant mode with web-starter's screens unchanged; both templates' CI and scripts working from subfolders; gVisor with the Go and bun builds.
- Once the task loop works, AI Empire can take its own remaining phase-1 tickets as tasks.
