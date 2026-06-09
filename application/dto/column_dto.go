package dto

import "time"

type ColumnDTO struct {
	ID        int64       `json:"id"`
	BoardID   int64       `json:"board_id"`
	Name      string      `json:"name"`
	Position  int         `json:"position"`
	WIPLimit  int         `json:"wip_limit"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`
	Cards     []*CardDTO  `json:"cards,omitempty"`
}

type CreateColumnRequest struct {
	Name     string `json:"name" binding:"required,max=128"`
	Position *int   `json:"position"`
	WIPLimit *int   `json:"wip_limit"`
}

type UpdateColumnRequest struct {
	Name     string `json:"name"`
	Position *int   `json:"position"`
	WIPLimit *int   `json:"wip_limit"`
}

type ReorderColumnsRequest struct {
	Columns []struct {
		ID       int64 `json:"id"`
		Position int64 `json:"position"`
	} `json:"columns" binding:"required"`
}
