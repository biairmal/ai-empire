package task

import (
	"net/http"

	"github.com/biairmal/go-sdk/lib/httpkit/response"
	"github.com/go-chi/chi/v5"

	"github.com/biairmal/ai-empire/server/internal/platform/httpx"
)

// columns are the board's column keys, in display order.
var columns = []string{"backlog", "queued", "in_progress", "waiting_for_you", "done"}

// Handler is the HTTP side of tasks.
type Handler struct{}

// NewHandler returns the task handlers.
func NewHandler() *Handler {
	return &Handler{}
}

// Register mounts the board routes on r (/v1/board). The owner group already
// checks empire:manage.
func (h *Handler) Register(r chi.Router) {
	r.Get("/", httpx.Handle(h.board))
}

// board answers GET /v1/board with every column and its cards.
//
//	@Summary     The board
//	@Description Every column in display order with its cards. Needs empire:manage.
//	@Tags        board
//	@Produce     json
//	@Security    BearerAuth
//	@Success     200 {object} response.BaseResponse[task.BoardResponse]
//	@Failure     401 {object} response.BaseResponse[any] "Missing, invalid or expired token"
//	@Failure     403 {object} response.BaseResponse[any] "No empire:manage"
//	@Failure     500 {object} response.BaseResponse[any] "Internal error"
//	@Router      /v1/board [get]
func (h *Handler) board(*http.Request) (any, error) {
	// shortcut: there is no task table yet, so every column is empty; the tasks ticket adds service and repository.
	out := &BoardResponse{Columns: make([]ColumnResponse, len(columns))}
	for i, key := range columns {
		out.Columns[i] = ColumnResponse{Key: key, Cards: []CardResponse{}}
	}
	return &response.Success{HTTPStatusCode: http.StatusOK, Data: out}, nil
}
