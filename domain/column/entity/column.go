package entity

import "time"

type Column struct {
	ID        int64     `json:"id"`
	BoardID   int64     `json:"board_id"`
	Name      string    `json:"name"`
	Position  int       `json:"position"`
	WIPLimit  int       `json:"wip_limit"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (c *Column) IsWIPExceeded(cardCount int) bool {
	if c.WIPLimit <= 0 {
		return false
	}
	return cardCount >= c.WIPLimit
}

func NewColumn(boardID int64, name string, position int) *Column {
	return &Column{
		BoardID:  boardID,
		Name:     name,
		Position: position,
	}
}
