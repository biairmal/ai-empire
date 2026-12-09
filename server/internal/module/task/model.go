package task

import (
	"time"

	"github.com/google/uuid"
)

// Priority orders the queue.
type Priority string

// Priorities of a task.
const (
	PriorityLow    Priority = "low"
	PriorityNormal Priority = "normal"
	PriorityHigh   Priority = "high"
)

// Task is one task row, without the fields later tickets add to the API.
type Task struct {
	ID           uuid.UUID
	TenantID     uuid.UUID
	ProjectID    uuid.UUID
	RepositoryID uuid.UUID
	Title        string
	Brief        string
	Priority     Priority
	State
	Version   int
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewTask is a task to create: what is inserted, and the created audit event's data.
type NewTask struct {
	ProjectID    uuid.UUID `json:"project_id"`
	RepositoryID uuid.UUID `json:"repository_id"`
	Title        string    `json:"title"`
	Brief        string    `json:"brief"`
	Priority     Priority  `json:"priority"`
}

// Card is a task as the board shows it.
type Card struct {
	Task
	ProjectName string
	CloneURL    string
}

// Column is the board column a status belongs to. Work in the pipeline is "in
// progress"; what needs the owner (a merge to approve, a blocker, a failure) is
// "waiting for you". A cancelled task is on no column.
func Column(s Status) string {
	switch s {
	case StatusBacklog:
		return "backlog"
	case StatusQueued:
		return "queued"
	case StatusRunning, StatusChecking, StatusReviewing, StatusPROpen:
		return "in_progress"
	case StatusAwaitingMerge, StatusBlocked, StatusFailed:
		return "waiting_for_you"
	case StatusDone:
		return "done"
	}
	return ""
}

// ownerEvents are the actions the owner can take through the API in this
// ticket; later tickets add resume, take over and mark ready.
var ownerEvents = []Event{EventStart, EventUnstart, EventCancel}

// Actions are the owner events allowed in s now, so the server and the web app
// can never disagree about a button.
func Actions(s State) []Event {
	out := []Event{}
	for _, ev := range ownerEvents {
		if _, err := Transition(s, ev); err == nil {
			out = append(out, ev)
		}
	}
	return out
}

// AuditEvent is one audit row of a task.
type AuditEvent struct {
	ActorKind string
	ActorID   string
	Action    string
	Data      map[string]any
	CreatedAt time.Time
}
