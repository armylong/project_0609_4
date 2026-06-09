package entity

import "time"

type Board struct {
	ID          int64     `json:"id"`
	UserID      int64     `json:"user_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Cover       string    `json:"cover"`
	Visibility  string    `json:"visibility"`
	Status      int       `json:"status"`
	Position    int       `json:"position"`
	StarCount   int       `json:"star_count"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	IsStarred   bool      `json:"is_starred,omitempty"`
}

func (b *Board) IsOwner(userID int64) bool {
	return b.UserID == userID
}

func (b *Board) CanEdit(role string) bool {
	return role == "owner" || role == "admin"
}

func NewBoard(userID int64, name, description string) *Board {
	return &Board{
		UserID:      userID,
		Name:        name,
		Description: description,
		Visibility:  "private",
		Status:      1,
	}
}
