package entity

import "time"

type Card struct {
	ID             int64      `json:"id"`
	BoardID        int64      `json:"board_id"`
	ColumnID       int64      `json:"column_id"`
	Title          string     `json:"title"`
	Description    string     `json:"description"`
	AssigneeID     int64      `json:"assignee_id"`
	CreatorID      int64      `json:"creator_id"`
	Priority       int        `json:"priority"`
	Position       int        `json:"position"`
	DueDate        *time.Time `json:"due_date"`
	StartDate      *time.Time `json:"start_date"`
	EstimatedHours float64    `json:"estimated_hours"`
	SpentHours     float64    `json:"spent_hours"`
	CardType       string     `json:"card_type"`
	Status         string     `json:"status"`
	CompletedAt    *time.Time `json:"completed_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

func (c *Card) IsOverdue() bool {
	if c.DueDate == nil {
		return false
	}
	return time.Now().After(*c.DueDate) && c.Status != "done"
}

func (c *Card) Complete() {
	now := time.Now()
	c.Status = "done"
	c.CompletedAt = &now
}

func (c *Card) Reopen() {
	c.Status = "open"
	c.CompletedAt = nil
}

func (c *Card) MoveToColumn(columnID int64, position int) {
	c.ColumnID = columnID
	c.Position = position
}

func NewCard(boardID, columnID, creatorID int64, title string) *Card {
	return &Card{
		BoardID:   boardID,
		ColumnID:  columnID,
		CreatorID: creatorID,
		Title:     title,
		Priority:  0,
		CardType:  "task",
		Status:    "open",
	}
}

type CardAssignee struct {
	CardID int64 `json:"card_id"`
	UserID int64 `json:"user_id"`
}
