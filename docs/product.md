# AI Empire product requirements

Product-wide requirements every phase spec builds on. Terms are defined in [CONTEXT.md](../CONTEXT.md); significant decisions are in [docs/adr/](adr/). Requirement IDs such as `WF-3` are stable so specs and tickets can cite them.

Derived on 2026-12-02 from the superseded requirements of 2026-11-15, with every earlier assumption confirmed and the building-block updates applied.

## 1. Summary

AI Empire is a self-hosted orchestrator that runs AI workers as a software factory. The owner describes work, workers produce the documents and the code, and the owner approves at the gates they choose. It runs on a VPS or a laptop and keeps working while the owner is away.

It is built for one software engineer who runs personal and client projects alone. Teammates may sign in later. Clients never sign in and receive exported documents.

The first version ends at merged code. Deployment and testing of the running product stay with each repository's own pipelines.

## 2. Goals, non-goals and anti-goals

### Goals

- **G-1** Run software work through workers with the owner approving only at configured gates.
- **G-2** Keep working unattended, and lose nothing when a machine restarts or goes down.
- **G-3** Make every output traceable: each task to its requirements, each design to its PRD, each change to what it replaced.
- **G-4** Spend few tokens: a strong model plans once, cheaper models execute from self-contained briefs.
- **G-5** Reuse the owner's building blocks instead of rebuilding what exists.
- **G-6** Serve both personal and client projects, with client data and credentials kept apart.
- **G-7** Support non-coding work such as research through the same orchestrator.
- **G-8** Avoid lock-in to one AI provider.

### Non-goals for the first version

- Deploying to staging or production, and end-to-end testing of a running product.
- Client or teammate accounts.
- Creating GitHub repositories on the owner's behalf.
- Creating or editing workflows in the web app.
- Approving or answering from a chat app such as Telegram.
- Exposure on the public internet.
- Workers that rewrite their own skills or memory without the owner's approval.
- Test plans, release notes, runbooks and deployment plans as document types.

### Anti-goals

These would be failures even if everything else works.

- **AG-1** An AI approves a document or a merge at a gate that requires the owner.
- **AG-2** A worker sees another client's code, documents, rules or credentials.
- **AG-3** State needed to resume work lives anywhere other than the database.
- **AG-4** An approved document is changed in place.
- **AG-5** A vague task reaches a worker.
- **AG-6** Failed or partial work is deleted before the owner can inspect it.
- **AG-7** A stuck task spends tokens in a loop with no limit.

## 3. Workflows and approval gates

- **WF-1** Workflows are a fixed set defined in YAML files. The owner adds or changes one by editing a file, not through the web app.
- **WF-2** Each stage names its profile, its output (a document type or code), and its default gate setting.
- **WF-3** Gate settings default per workflow and can be overridden per project. A stage without a gate continues automatically. A stage with a gate does not continue until the owner decides.
- **WF-4** The first version ships these workflows:

| Workflow | When to use it | Stages |
|---|---|---|
| New feature | The documents never covered it | PRD, technical design, UI/UX design when there is a UI, task plan, implementation, review and merge |
| Quick fix | The code does not do what the documents say | Task, review and merge. No document changes and no document gate. |
| Change request | The behaviour should differ from what the documents say | Impact analysis, revised documents, new or changed tasks, review and merge |
| Research | Non-coding work | Research task producing a report, which stops at a gate by default |
| Onboarding baseline | An existing codebase worth documenting | Workers read the code and write a baseline PRD and technical design |

- **WF-5** Before writing a PRD or a technical design, the worker posts its open questions as one batch, each with a suggested answer. The owner answers or accepts the suggestions. Questions can be switched off per project.
- **WF-6** Any assumption a worker still makes is recorded in the document as a visible item the owner can challenge.
- **WF-7** At a gate the owner can approve, request changes on the whole document or on specific items, edit an item directly, or reject.
- **WF-8** On a change request, the worker revises only the flagged items and the review shows only the differences.
- **WF-9** A direct edit by the owner creates a new item version with the owner as author.
- **WF-10** Each project is set to automatic or manual task start. Automatic queues a task as soon as its dependencies are done. Manual keeps tasks in a backlog until the owner moves them.
- **WF-11** A task never runs before every task it depends on has finished. A coding task counts as finished only when its pull request is merged into the default branch, so a dependent task always reads merged code.
- **WF-12** A task has a simple priority that orders it in the queue.
- **WF-13** The owner can take over any task and finish it by hand on the same branch. Tests, review and the merge gate then run as usual. An earlier stage of a request can be reopened while none of its tasks has started, and only what depends on the changed items is redone; after that, changes go through a change request. Cancelling a request discards its drafts and leaves approved items marked not implemented. When code differs slightly from an approved design item, the worker files a deviation, shown with the pull request as a proposed change to that item and accepted or rejected with the merge; a large mismatch blocks the task. Automatic completeness and trace checks always run on documents and plans. An AI critic pass on the PRD and technical design is on by default and can be switched off per project and per stage.
- **WF-14** Each request is its own increment. There are no sprints or milestones in the first version.

## 4. Documents

- **DOC-1** The database is the only source for documents. Markdown and PDF are produced on export (ADR 0005).
- **DOC-2** A document is made of items. Each item has a stable ID such as `FR-012`, a type, and its own version history.
- **DOC-3** The web app always presents and approves a document as one page, with item IDs shown beside the text.
- **DOC-4** A revision is shown as the whole document with added, changed and removed items highlighted.
- **DOC-5** An approved document is never edited in place. Any later change goes through a change request.
- **DOC-6** A replaced item version stays readable and is marked **replaced**. **Rejected** is reserved for drafts the owner turned down.
- **DOC-7** Every item version records its author (owner or a profile and its version) and the task that produced it.
- **DOC-8** New requirements found later are added as new items or new versions on the same project. Each project has one living PRD and one living technical design, and every request proposes its own set of changes to them. A document can be divided into named areas when it grows large. Requests draft in parallel. When two change the same existing item, the second is flagged stale once the first is approved, and that item is redone. Acceptance criteria live inside their requirement and are cited as FR-012.2.
- **DOC-9** The first version produces these document types:

| Type | Contains | Traces to |
|---|---|---|
| PRD | Goals, users, numbered requirements, assumptions | The original request |
| Technical design (TRD) | Architecture, components, API contracts, data model, building blocks used | Requirements |
| Decision record (ADR) | One significant technical choice and its reasons, kept as an item inside the technical design | The design item it supports |
| UI/UX design | Screens, flows and states, each with a clickable prototype | Requirements |
| Task plan | Tasks with full briefs and dependencies | Requirements and design items |
| Change request | What changes and why | Old item versions and their replacements |
| Research report | Findings and sources | The research request |

- **DOC-10** The UI/UX stage builds prototypes from web-starter's design-system components and tokens, following its reference module pattern. Prototypes are HTML files served by the app. Each screen item carries a link the owner opens from the review page. The owner can also attach their own images or links to a screen item.
- **DOC-11** A change request starts with an impact step that lists the affected requirements, design items, tasks and code areas from the trace links.
- **DOC-12** A change request generates only new or changed tasks.
- **DOC-13** A project, a single document or a selection of documents can be exported to Markdown and PDF for handover to a client. Export includes only approved versions by default. PDFs carry the client and project name, a version and a date, with no custom branding.
- **DOC-14** Items written by the onboarding baseline are marked **inferred from code** until the owner reviews them.

## 5. Knowledge graph and token saving

- **KG-1** Items, their versions, tasks, pull requests and code areas are nodes in one graph stored in the database. Trace links are its edges.
- **KG-2** From any node the owner and the workers can ask what it derives from and what depends on it.
- **KG-3** A worker's brief is assembled from the graph. It contains only the items linked to its task and the rule layers that apply, never whole documents and never another client's content. From phase 3, items are also searchable by meaning and by keyword inside the same database (pgvector and PostgreSQL full-text search), always limited to the one project.
- **KG-4** Each registered repository has a code map: modules, functions, routes, imports and call relationships. It is built by parsing, with no AI cost, and refreshed after every merge to the default branch.
- **KG-5** The code map is part of the graph, so a requirement can be traced to the code that implements it.
- **KG-6** The planner queries the code map to name files and signatures. It does not scan the repository for what the map already answers.
- **KG-7** The preferred tool for the code map is codegraph, kept behind AI Empire's own index so it can be replaced, confirmed by a short trial in phase 3.
- **KG-8** Every task in a plan carries a full brief: the repository and the files or modules to create or change; the signatures, endpoints or components to add or modify; acceptance criteria, each tied to a requirement ID; the tests to write; what is out of scope; the document items it needs, by ID; the tasks it depends on.
- **KG-9** A plan is refused when a task lacks a required field, names a file that is neither in the code map nor marked new, or cites an unknown item ID. Strict briefs apply from phase 2, with the planner reading the repository read-only and the plan checked against the real repository before review. A plan belongs to its request. One task produces one pull request in one repository; a feature spanning backend and frontend becomes several tasks linked by dependencies.
- **KG-10** Two tasks with no dependency path between them may not list the same file.
- **KG-11** A task's code-map slice is rebuilt when a worker picks it up and again after a merge conflict.
- **KG-12** Rust Token Killer can be switched on per profile or machine to shrink command output before the model reads it.
- **KG-13** A building-block registry lists each template, service and library with its repository, kind, stack, what it provides and how to use it. Each block has a code map.
- **KG-14** The architect must consult the registry. Every technical design states which blocks it uses and gives a reason for anything built new that a block already covers. The reviewer checks the same in code.
- **KG-15** The registry starts with go-service-template and web-starter (templates), go-identity (service) and go-sdk (library).

## 6. Workers and execution

### Runtime

- **EX-1** Workers run behind a runtime adapter with one small interface: run this task with this brief and report the result.
- **EX-2** Each profile picks its runtime, model and an optional endpoint.
- **EX-3** The first version ships the Claude Code adapter, run headless. Personal projects (no client) may use the owner's subscription through a long-lived `claude setup-token` token stored in the app, limited to one worker at a time per subscription credential. Client projects always use an API key. (ADR 0003)
- **EX-4** A second adapter serves research profiles with a non-Claude model such as Gemini. Gemini CLI or Hermes is decided in phase 5.
- **EX-5** A runtime that learns by rewriting its own skills or memory may only do so with the owner's approval, and never across clients.

### Machines, slots and the queue

- **EX-6** Several machines can take tasks. Each runs several workers at once.
- **EX-7** Each machine has a parallel-task limit set in the web app, from zero up to a hard maximum set on the machine itself. Zero pauses the machine.
- **EX-8** Lowering a limit never stops a running task. The machine stops taking new work until it is under the limit.
- **EX-9** Slots are generic. A slot takes on the profile its task needs.
- **EX-10** A machine can have optional caps per profile. A cap is a maximum and never reserves a slot. A cap of zero means the machine never runs that profile.
- **EX-11** When no slot is free, a task waits in the queue in priority order.
- **EX-12** A machine only takes a task when it has the runtime, skills and stack image the task's profile needs. Otherwise the task shows why it cannot run there.

### Isolation

- **EX-13** Each task runs in its own container holding that task's checkout, which the worker can change, and the tools for its stack. The other repositories of the same project are included read-only at their default branch. Repositories of other projects are never included. Each stack has a recipe file (a Dockerfile); AI Empire builds the stack's image from it and rebuilds when the recipe changes. Recipes ship for the Go service stack (matching go-service-template and go-sdk v0.6.0) and the Next.js web stack (bun, matching web-starter). A new stack needs its own recipe before tasks can run on it.
- **EX-14** Inside the container the worker can run shell commands, including tests, builds and package installs.
- **EX-15** The container cannot reach other projects, the AI Empire database, the GitHub token or the machine's own credentials. Network access is limited to an allowlist (ADR 0001, ADR 0004).
- **EX-16** Credentials are stored encrypted per client or project; the owner's subscription credential may also be stored once for all personal projects. A task receives only its own project's or its client's credentials, or for a personal project the owner's subscription.

### Path of a coding task

1. The worker works on its own branch in an isolated checkout.
2. The repository's check command runs. A failure returns to the worker with the output, up to the retry limit.
3. A reviewer profile checks the change against the acceptance criteria, the stack rules and the building-block registry. Findings return to the developer worker.
4. The machine agent opens a pull request on GitHub, titled in the repository's PR convention and filling its PR template with the task, its requirement IDs and the review summary.
5. At the merge gate, the change waits for the owner when the project requires approval. Otherwise it merges once checks and review pass.

- **EX-17** Code review by the owner happens on GitHub. Approving in the app and merging on GitHub both count as approval. Each pull request is approved and merged on its own, never as a group.
- **EX-18** The app learns of a merge by polling GitHub. No inbound port is opened for GitHub.
- **EX-19** The first task of a new repository is a scaffold task that applies the right template.
- **EX-20** A research task follows the same queue, slot and gate rules and produces a report instead of a pull request.
- **EX-21** A worker's brief points it at the repository's `AGENTS.md` and `CONTRIBUTING.md`, so it follows that repository's code rules and Definition of Done.

## 7. State and recovery

- **ST-1** Every task, stage, approval, queue position and worker assignment is stored in the database. Restarting the app or a machine loses nothing.
- **ST-2** A task whose worker disappeared returns to the queue automatically.
- **ST-3** Progress is saved to the task's branch as the worker goes. The next attempt continues from that work.
- **ST-4** After three failed attempts a task stops and waits for the owner. The limit is configurable.
- **ST-5** Blocked is a separate state from failed. A worker that cannot continue for an outside reason stops, states the reason, and waits for the owner. It does not count as a failed attempt.
- **ST-6** A blocked task is never restarted automatically, and a worker never unblocks itself.
- **ST-7** On a stopped task the owner can resume with a note that is added to the brief, take over and finish by hand, or cancel.
- **ST-8** Failed and partial work is kept until the task completes, is cancelled, or the owner removes it.
- **ST-9** Every state change is recorded with who or what made it and when. The record cannot be altered.
- **ST-10** The database is backed up on a schedule, since it is the only copy of the documents.

## 8. Profiles and rules

- **PR-1** A profile holds a name and role, a runtime and model, role instructions, the skills and plugins to enable, permissions, the stacks it can work on, and what it produces.
- **PR-2** Profiles are created and edited in the web app and stored in the database with version history.
- **PR-3** Every document version and code change records the profile and profile version that produced it.
- **PR-4** The app ships a default set: product manager, solution architect, UI/UX designer, planner, backend developer, frontend developer, reviewer and researcher. Planner and reviewer are their own profiles.
- **PR-5** Profiles can be exported and imported as YAML. Skills attach to a profile at a pinned version. A skill enters the store only after the owner approves it, and each run records the skill set it used.
- **PR-6** A task is never given to a profile whose stacks do not include the repository's stack.
- **RU-1** A stack is separate from a profile. It holds coding rules, a review checklist, the build, test and lint commands, and the building blocks to use.
- **RU-2** Rules apply in four layers: global, then stack, then client, then project. The more specific layer wins.
- **RU-3** A worker's brief receives only the layers that apply to its task.
- **RU-4** Rules are edited in the web app and versioned, like profiles.

## 9. Web app, access, notifications and cost

- **UI-1** The web app is the owner's only interface in the first version. It works on a phone and a laptop.
- **UI-2** Pages: Board, Requests, Questions, Approvals, Documents, Task, Projects, Profiles and rules, Building blocks, Machines, Costs.
- **UI-3** All AI-written content is displayed as untrusted text. It cannot run scripts in the owner's browser.
- **AC-1** One owner signs in through go-identity in single-tenant mode. Teammate accounts can be added later without reworking the data, because every action records its actor.
- **AC-2** The app is reachable only over Tailscale in the first version.
- **AC-3** The app must be able to sit behind a public domain later without redesign.
- **NO-1** The owner gets a push notification (ntfy) for an approval waiting, questions from a worker, a blocked task, a failed task, a finished workflow and a budget reached.
- **NO-2** Each notification links to the page where the owner acts. The owner chooses which events notify.
- **CO-1** Tokens and cost are recorded for every worker run and totalled per task, workflow, project and client.
- **CO-2** On a subscription the figures are token counts and an estimated cost at API prices.
- **CO-3** The owner can set a budget per project and a global daily cap. When one is reached, running tasks finish, nothing new starts, and the owner is notified.
- **CO-4** When the subscription's usage allowance runs out, claiming pauses for that credential until it resets. Tasks are not marked failed.

## 10. Technology and deployment

AI Empire is built on the owner's own building blocks, which also tests them.

| Part | Choice |
|---|---|
| Backend | Go, started from go-service-template `main` (after its P0 security fix is merged), using go-sdk v0.6.0. One binary serves the API and runs the scheduler. |
| Tracing | The template's OpenTelemetry tracing as shipped. The machine agent calls the API through go-sdk's traced HTTP client. |
| Database | PostgreSQL for everything, including the queue and the knowledge graph. One database, separate schemas for the app and go-identity. |
| Web app | Next.js on bun, started from web-starter. API types generated from `../server/api/swagger`. |
| Machine agent | A Go program installed on each machine as a system service; it claims tasks, handles git and GitHub, and launches containers. |
| Sign-in | go-identity, single-tenant mode, from the first phase. |
| Deployment | Docker Compose, the same on a VPS and on a laptop. |
| Code hosting | GitHub. The app needs push and pull-request access to registered repositories only. |

- **TE-1** The same installation runs on a VPS or locally on a laptop with no code changes.
- **TE-2** No separate queue or graph database in the first version.
- **TE-3** The repository starts new. Ideas come from the old ai-empire repo, not its code structure.

## 11. Build phases

Each phase ends in something the owner can use, and gets its own spec under `.scratch/`.

1. **The running factory.** Sign-in, clients, projects and repositories, hand-written tasks, the queue and slots, a container per task, checks, AI review, pull request, merge gate, crash recovery, and a board with a task page.
   - Done when: the owner hands it a task from a phone and gets a pull request, and a task survives the machine being restarted mid-run.
2. **Documents and workflows.** Item-based documents, the PRD, technical design and task plan stages, clarifying questions, gates and the review page, trace links, profiles and layered rules.
   - Done when: the owner describes a feature and it runs through approved documents to merged code, with every task traceable to its requirements.
3. **Token saving.** The code map, strict task briefs with plan validation, the building-block registry and Rust Token Killer.
   - Done when: a cheaper model completes implementation tasks from the brief alone, and a design that ignores an existing building block is caught.
4. **Change and handover.** Change requests with impact analysis, quick fix, Markdown and PDF export, onboarding with baseline, UI/UX prototypes, budgets and push notifications.
   - Done when: a delivered feature is changed through a change request that touches only the affected items and tasks, and the project's documents are exported for a client.
5. **Beyond code.** The research workflow and the second, non-Claude adapter.
   - Done when: a research request produces a report using a non-Claude model.

## 12. Open questions

- **Second adapter.** Gemini CLI or Hermes for research. Decided in phase 5.
- **Code map tool.** Trial codegraph in phase 3; adopt it if it works well.
- **Subscription terms.** Settled for now by ADR 0003; re-check Anthropic's terms before lifting the one-worker cap.
