package task

import (
	"net/url"
	"strings"
	"time"
)

// CreateTaskRequest is the body of POST /v1/tasks. The task starts in the
// backlog, or queued when its project starts tasks automatically.
type CreateTaskRequest struct {
	ProjectID    string `json:"project_id" validate:"required,uuid"`
	RepositoryID string `json:"repository_id" validate:"required,uuid"`
	Title        string `json:"title" validate:"required,max=200"`
	// Brief is plain text: shown as text, never as HTML.
	Brief    string `json:"brief" validate:"required,max=50000"`
	Priority string `json:"priority" validate:"omitempty,oneof=low normal high" enums:"low,normal,high"`
}

// trim drops surrounding spaces so a title of only spaces is refused as empty.
func (r *CreateTaskRequest) trim() {
	r.Title = strings.TrimSpace(r.Title)
	r.Brief = strings.TrimSpace(r.Brief)
}

// TaskResponse is one task. Actions lists the owner actions allowed now.
type TaskResponse struct { //nolint:revive // named for its resource, like the board's CardResponse
	ID           string    `json:"id" validate:"required"`
	ProjectID    string    `json:"project_id" validate:"required"`
	RepositoryID string    `json:"repository_id" validate:"required"`
	Title        string    `json:"title" validate:"required"`
	Brief        string    `json:"brief" validate:"required"`
	Status       string    `json:"status" validate:"required" enums:"backlog,queued,running,checking,reviewing,pr_open,awaiting_merge,blocked,failed,done,cancelled"` //nolint:lll // the enum list is one tag
	Priority     string    `json:"priority" validate:"required" enums:"low,normal,high"`
	HeldBy       string    `json:"held_by" validate:"required" enums:"agent,owner"`
	Version      int       `json:"version" validate:"required"`
	CreatedAt    time.Time `json:"created_at" validate:"required"`
	UpdatedAt    time.Time `json:"updated_at" validate:"required"`
	Actions      []string  `json:"actions" validate:"required" enums:"start,unstart,cancel"`
}

func newTaskResponse(t *Task) *TaskResponse {
	return &TaskResponse{
		ID: t.ID.String(), ProjectID: t.ProjectID.String(), RepositoryID: t.RepositoryID.String(), Title: t.Title,
		Brief: t.Brief, Status: string(t.Status), Priority: string(t.Priority), HeldBy: string(t.HeldBy),
		Version: t.Version, CreatedAt: t.CreatedAt.UTC(), UpdatedAt: t.UpdatedAt.UTC(), Actions: actionNames(t.State),
	}
}

func actionNames(s State) []string {
	acts := Actions(s)
	out := make([]string, len(acts))
	for i, a := range acts {
		out[i] = string(a)
	}
	return out
}

// AuditEventResponse is one change recorded about a task.
type AuditEventResponse struct {
	ActorKind string         `json:"actor_kind" validate:"required" enums:"owner,machine,server"`
	ActorID   string         `json:"actor_id" validate:"required"`
	Action    string         `json:"action" validate:"required"`
	Data      map[string]any `json:"data" validate:"required"`
	CreatedAt time.Time      `json:"created_at" validate:"required"`
}

// AuditResponse is the data of GET /v1/tasks/{id}/audit, oldest first.
type AuditResponse struct {
	Items []AuditEventResponse `json:"items" validate:"required"`
}

// BoardResponse is the owner's board: one column per stage, in display order.
type BoardResponse struct {
	Columns []ColumnResponse `json:"columns" validate:"required"`
}

// ColumnResponse is one board column and its cards, newest first.
type ColumnResponse struct {
	Key   string         `json:"key" validate:"required" enums:"backlog,queued,in_progress,waiting_for_you,done"`
	Cards []CardResponse `json:"cards" validate:"required"`
}

// CardResponse is one task on the board. Actions lists the owner actions
// allowed now, so a card never offers a button the server would refuse.
type CardResponse struct {
	ID          string    `json:"id" validate:"required"`
	Title       string    `json:"title" validate:"required"`
	Status      string    `json:"status" validate:"required" enums:"backlog,queued,running,checking,reviewing,pr_open,awaiting_merge,blocked,failed,done,cancelled"` //nolint:lll // the enum list is one tag
	Priority    string    `json:"priority" validate:"required" enums:"low,normal,high"`
	HeldBy      string    `json:"held_by" validate:"required" enums:"agent,owner"`
	ProjectID   string    `json:"project_id" validate:"required"`
	ProjectName string    `json:"project_name" validate:"required"`
	Repository  string    `json:"repository" validate:"required"`
	CreatedAt   time.Time `json:"created_at" validate:"required"`
	Actions     []string  `json:"actions" validate:"required" enums:"start,unstart,cancel"`
}

func newBoardResponse(cards []*Card) *BoardResponse {
	out := &BoardResponse{Columns: make([]ColumnResponse, len(columns))}
	idx := map[string]int{}
	for i, key := range columns {
		out.Columns[i] = ColumnResponse{Key: key, Cards: []CardResponse{}}
		idx[key] = i
	}
	for _, c := range cards {
		col, ok := idx[Column(c.Status)]
		if !ok {
			continue
		}
		out.Columns[col].Cards = append(out.Columns[col].Cards, CardResponse{
			ID: c.ID.String(), Title: c.Title, Status: string(c.Status), Priority: string(c.Priority),
			HeldBy: string(c.HeldBy), ProjectID: c.ProjectID.String(), ProjectName: c.ProjectName,
			Repository: repoName(c.CloneURL), CreatedAt: c.CreatedAt.UTC(), Actions: actionNames(c.State),
		})
	}
	return out
}

// repoName is "owner/repo" from a GitHub clone URL.
func repoName(cloneURL string) string {
	u, err := url.Parse(cloneURL)
	if err != nil {
		return cloneURL
	}
	return strings.TrimSuffix(strings.TrimPrefix(u.Path, "/"), ".git")
}
