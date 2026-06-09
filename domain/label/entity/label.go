package entity

import "time"

type Label struct {
	ID        int64     `json:"id"`
	BoardID   int64     `json:"board_id"`
	Name      string    `json:"name"`
	Color     string    `json:"color"`
	CreatedAt time.Time `json:"created_at"`
}

func NewLabel(boardID int64, name, color string) *Label {
	return &Label{
		BoardID: boardID,
		Name:    name,
		Color:   color,
	}
}
