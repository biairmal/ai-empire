package task

// BoardResponse is the owner's board: one column per stage, in display order.
type BoardResponse struct {
	Columns []ColumnResponse `json:"columns" validate:"required"`
}

// ColumnResponse is one board column and its cards.
type ColumnResponse struct {
	Key   string         `json:"key" validate:"required" enums:"backlog,queued,in_progress,waiting_for_you,done"`
	Cards []CardResponse `json:"cards" validate:"required"`
}

// CardResponse is one task on the board.
type CardResponse struct {
	ID    string `json:"id" validate:"required"`
	Title string `json:"title" validate:"required"`
}
