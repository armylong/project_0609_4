package dto

import "time"

type CardDTO struct {
	ID             int64          `json:"id"`
	BoardID        int64          `json:"board_id"`
	ColumnID       int64          `json:"column_id"`
	Title          string         `json:"title"`
	Description    string         `json:"description"`
	AssigneeID     int64          `json:"assignee_id"`
	CreatorID      int64          `json:"creator_id"`
	Priority       int            `json:"priority"`
	Position       int            `json:"position"`
	DueDate        *time.Time     `json:"due_date"`
	StartDate      *time.Time     `json:"start_date"`
	EstimatedHours float64        `json:"estimated_hours"`
	SpentHours     float64        `json:"spent_hours"`
	CardType       string         `json:"card_type"`
	Status         string         `json:"status"`
	CompletedAt    *time.Time     `json:"completed_at"`
	IsOverdue      bool           `json:"is_overdue"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	Labels         []*LabelDTO    `json:"labels,omitempty"`
	Checklists     []*ChecklistDTO `json:"checklists,omitempty"`
	Comments       []*CommentDTO  `json:"comments,omitempty"`
	Attachments    []*AttachmentDTO `json:"attachments,omitempty"`
	Assignees      []*CardAssigneeDTO `json:"assignees,omitempty"`
}

type CreateCardRequest struct {
	ColumnID       int64      `json:"column_id" binding:"required"`
	Title          string     `json:"title" binding:"required,max=256"`
	Description    string     `json:"description"`
	AssigneeID     int64      `json:"assignee_id"`
	Priority       *int       `json:"priority"`
	DueDate        *time.Time `json:"due_date"`
	StartDate      *time.Time `json:"start_date"`
	EstimatedHours *float64   `json:"estimated_hours"`
	CardType       string     `json:"card_type"`
}

type UpdateCardRequest struct {
	Title          string     `json:"title"`
	Description    string     `json:"description"`
	AssigneeID     *int64     `json:"assignee_id"`
	Priority       *int       `json:"priority"`
	DueDate        *time.Time `json:"due_date"`
	StartDate      *time.Time `json:"start_date"`
	EstimatedHours *float64   `json:"estimated_hours"`
	SpentHours     *float64   `json:"spent_hours"`
	CardType       string     `json:"card_type"`
}

type MoveCardRequest struct {
	ColumnID int64 `json:"column_id" binding:"required"`
	Position int   `json:"position"`
}

type CardAssigneeDTO struct {
	UserID   int64  `json:"user_id"`
	Username string `json:"username,omitempty"`
}
