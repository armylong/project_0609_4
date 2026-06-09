package dto

import "time"

type BoardDTO struct {
	ID          int64     `json:"id"`
	UserID      int64     `json:"user_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Cover       string    `json:"cover"`
	Visibility  string    `json:"visibility"`
	Status      int       `json:"status"`
	Position    int       `json:"position"`
	StarCount   int       `json:"star_count"`
	IsStarred   bool      `json:"is_starred"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Members     []*MemberDTO `json:"members,omitempty"`
	Labels      []*LabelDTO  `json:"labels,omitempty"`
	Columns     []*ColumnDTO `json:"columns,omitempty"`
}

type CreateBoardRequest struct {
	Name        string `json:"name" binding:"required,max=128"`
	Description string `json:"description"`
	Cover       string `json:"cover"`
	Visibility  string `json:"visibility"`
}

type UpdateBoardRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Cover       string `json:"cover"`
	Visibility  string `json:"visibility"`
	Status      *int   `json:"status"`
	Position    *int   `json:"position"`
}

type BoardStatsDTO struct {
	ColumnCount  int            `json:"column_count"`
	CardCount    int            `json:"card_count"`
	MemberCount  int            `json:"member_count"`
	StatusCounts map[string]int `json:"status_counts"`
}
