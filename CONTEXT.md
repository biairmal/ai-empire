# AI Empire

A self-hosted orchestrator that runs AI workers as a software factory: the owner describes work, workers produce documents and code, and the owner approves at chosen gates.

## Language

### People and ownership

**Owner**:
The one software engineer who runs AI Empire and approves its work.
_Avoid_: User, admin

**Client**:
An optional owner of projects, for client work. Personal projects have none.
_Avoid_: Customer, tenant

**Project**:
A body of work with one or more repositories and its own rules, credentials, budget and approval settings.

**Repository**:
A GitHub repo the owner created and registered to a project, tagged with one stack.
_Avoid_: Repo (in docs), codebase

### Work

**Request**:
What the owner submits to start work: a feature, fix, change or research, run through one workflow.

**Workflow**:
An ordered list of stages for one kind of request.

**Stage**:
One step of a workflow: which profile does it, what it produces, whether it stops at a gate.

**Task**:
One unit of work a worker executes in one repository, with a self-contained brief and its dependencies.
_Avoid_: Job, ticket, issue

**Brief**:
Everything a worker is given for one task, assembled by the server.
_Avoid_: Prompt

**Gate**:
A point where work stops until the owner decides.

### Execution

**Worker**:
One AI session executing one task inside its own container.
_Avoid_: Agent, bot

**Machine**:
A VPS or laptop that takes tasks, with its own slot limits.
_Avoid_: Node, host, runner

**Machine agent**:
The trusted program on each machine that claims tasks, handles git and GitHub, and starts containers for workers.
_Avoid_: Agent (alone), worker, runner

**Slot**:
Capacity for one worker on a machine; it takes on whatever profile its task needs.

**Scheduler**:
The server's background mode that runs timed jobs: expiring leases, polling GitHub, delivering the outbox.
_Avoid_: Worker (for this)

**Profile**:
A role definition: runtime, model, instructions, skills, permissions, stacks and output.
_Avoid_: Role, persona

**Stack**:
A technology such as Go service or Next.js web, with its rules, review checklist, commands and image recipe.

**Building block**:
A registered template, service or library of the owner's that new work must reuse.

### Documents

**Document**:
A PRD, technical design, task plan or report, presented as one page and made of items.

**Item**:
The smallest traceable unit of a document (one requirement, decision, screen or task), with its own ID and versions.

**Trace link**:
A typed connection between items, or from an item to code. Together they form the knowledge graph.
