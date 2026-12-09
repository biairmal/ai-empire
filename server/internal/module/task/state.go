package task

import "fmt"

// Status is where a task is in its life. The board's columns derive from it.
type Status string

// Every status a task can have.
const (
	StatusBacklog       Status = "backlog"
	StatusQueued        Status = "queued"
	StatusRunning       Status = "running"
	StatusChecking      Status = "checking"
	StatusReviewing     Status = "reviewing"
	StatusPROpen        Status = "pr_open"
	StatusAwaitingMerge Status = "awaiting_merge"
	StatusBlocked       Status = "blocked"
	StatusFailed        Status = "failed"
	StatusDone          Status = "done"
	StatusCancelled     Status = "cancelled"
)

// Statuses lists every status.
var Statuses = []Status{
	StatusBacklog, StatusQueued, StatusRunning, StatusChecking, StatusReviewing, StatusPROpen,
	StatusAwaitingMerge, StatusBlocked, StatusFailed, StatusDone, StatusCancelled,
}

// Holder says who may work on a task: an agent (a machine) or the owner.
type Holder string

// Holders of a task.
const (
	HeldByAgent Holder = "agent"
	HeldByOwner Holder = "owner"
)

// RunMode says what a claimed task runs: the whole loop, or only the checks
// (after the owner finished the work by hand).
type RunMode string

// Run modes of a task.
const (
	RunFull      RunMode = "full"
	RunCheckOnly RunMode = "check_only"
)

// Event is something that happens to a task. A spec row with a condition
// ("retries left", "none left") is one event per branch, so the choice is made
// by the caller and the transition stays a pure table lookup.
type Event string

// Every event of the state machine, in the order of the spec's table.
const (
	EventStart               Event = "start"                 // owner starts, or the project is automatic
	EventMarkReady           Event = "mark_ready"            // owner finished an owner-held task by hand
	EventClaim               Event = "claim"                 // a machine claims it
	EventUnstart             Event = "unstart"               // owner moves a queued task back
	EventWorkerFinished      Event = "worker_finished"       //
	EventWorkerBlocked       Event = "worker_blocked"        // worker wrote a blocker
	EventCheckPassed         Event = "check_passed"          //
	EventCheckFailedRetry    Event = "check_failed_retry"    // check failed, retries left
	EventReviewFindingsRetry Event = "review_findings_retry" // findings, rounds left
	EventReviewDone          Event = "review_done"           // passes, or rounds used up
	EventPRNeedsApproval     Event = "pr_needs_approval"     // checks pass; approval required or findings open
	EventPRMerged            Event = "pr_merged"             // checks pass; no approval needed; server merged
	EventPRNeedsRework       Event = "pr_needs_rework"       // checks fail or conflict
	EventPRClosed            Event = "pr_closed"             // closed unmerged
	EventApprove             Event = "approve"               // owner approves, or merges on GitHub
	EventRequestChanges      Event = "request_changes"       //
	EventLeaseLostRetry      Event = "lease_lost_retry"      // lease expired or run errored, attempts left
	EventLeaseLostFail       Event = "lease_lost_fail"       // same, none left
	EventResume              Event = "resume"                // owner resumes with a note
	EventTakeOver            Event = "take_over"             //
	EventCancel              Event = "cancel"                //
)

// Events lists every event.
var Events = []Event{
	EventStart, EventMarkReady, EventClaim, EventUnstart, EventWorkerFinished, EventWorkerBlocked, EventCheckPassed,
	EventCheckFailedRetry, EventReviewFindingsRetry, EventReviewDone, EventPRNeedsApproval, EventPRMerged,
	EventPRNeedsRework, EventPRClosed, EventApprove, EventRequestChanges, EventLeaseLostRetry, EventLeaseLostFail,
	EventResume, EventTakeOver, EventCancel,
}

// State is the part of a task the state machine reads and writes.
type State struct {
	Status  Status
	HeldBy  Holder
	RunMode RunMode
}

// rule is one row of the spec's table. from is every status the event may
// happen in; to is where it goes. A zero heldBy matches either holder; to's
// HeldBy and RunMode are kept unless the row sets them.
type rule struct {
	from    []Status
	heldBy  Holder
	to      Status
	setHeld Holder
	setMode RunMode
}

var (
	inProgress = []Status{StatusRunning, StatusChecking, StatusReviewing}
	// open is every status but done; a cancelled task stays cancelled.
	open = []Status{
		StatusBacklog, StatusQueued, StatusRunning, StatusChecking, StatusReviewing, StatusPROpen,
		StatusAwaitingMerge, StatusBlocked, StatusFailed,
	}
)

// table is the spec's task state machine: the only place a status changes.
var table = map[Event]rule{
	// An owner-held backlog task is not started: it has to be marked ready, or no agent could ever claim it.
	EventStart: {from: []Status{StatusBacklog}, heldBy: HeldByAgent, to: StatusQueued},
	EventMarkReady: {
		from: []Status{StatusBacklog}, heldBy: HeldByOwner, to: StatusQueued, setMode: RunCheckOnly,
	},
	EventClaim:               {from: []Status{StatusQueued}, to: StatusRunning},
	EventUnstart:             {from: []Status{StatusQueued}, to: StatusBacklog},
	EventWorkerFinished:      {from: []Status{StatusRunning}, to: StatusChecking},
	EventWorkerBlocked:       {from: []Status{StatusRunning}, to: StatusBlocked},
	EventCheckPassed:         {from: []Status{StatusChecking}, to: StatusReviewing},
	EventCheckFailedRetry:    {from: []Status{StatusChecking}, to: StatusRunning},
	EventReviewFindingsRetry: {from: []Status{StatusReviewing}, to: StatusRunning},
	EventReviewDone:          {from: []Status{StatusReviewing}, to: StatusPROpen},
	EventPRNeedsApproval:     {from: []Status{StatusPROpen}, to: StatusAwaitingMerge},
	EventPRMerged:            {from: []Status{StatusPROpen}, to: StatusDone},
	EventPRNeedsRework:       {from: []Status{StatusPROpen}, to: StatusQueued},
	EventPRClosed:            {from: []Status{StatusPROpen, StatusAwaitingMerge}, to: StatusBlocked},
	EventApprove:             {from: []Status{StatusAwaitingMerge}, to: StatusDone},
	EventRequestChanges:      {from: []Status{StatusAwaitingMerge}, to: StatusQueued},
	EventLeaseLostRetry:      {from: inProgress, to: StatusQueued},
	EventLeaseLostFail:       {from: inProgress, to: StatusFailed},
	EventResume:              {from: []Status{StatusBlocked, StatusFailed}, to: StatusQueued},
	EventTakeOver: {
		from: []Status{StatusBlocked, StatusFailed, StatusQueued, StatusBacklog}, to: StatusBacklog, setHeld: HeldByOwner,
	},
	EventCancel: {from: open, to: StatusCancelled},
}

// IllegalTransitionError says an event is not allowed in a task's state.
type IllegalTransitionError struct {
	Event Event
	From  State
}

func (e *IllegalTransitionError) Error() string {
	return fmt.Sprintf("cannot %s a task that is %s", e.Event, e.From.Status)
}

// Transition returns the state after ev happens to a task in from, or an
// *IllegalTransitionError when the table does not allow it.
func Transition(from State, ev Event) (State, error) {
	r, ok := table[ev]
	if !ok || !hasStatus(r.from, from.Status) || (r.heldBy != "" && r.heldBy != from.HeldBy) {
		return from, &IllegalTransitionError{Event: ev, From: from}
	}
	to := from
	to.Status = r.to
	if r.setHeld != "" {
		to.HeldBy = r.setHeld
	}
	if r.setMode != "" {
		to.RunMode = r.setMode
	}
	return to, nil
}

func hasStatus(set []Status, s Status) bool {
	for _, x := range set {
		if x == s {
			return true
		}
	}
	return false
}
