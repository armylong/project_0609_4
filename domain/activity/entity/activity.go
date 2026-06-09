package entity

import "time"

type Activity struct {
	ID         int64     `json:"id"`
	BoardID    int64     `json:"board_id"`
	UserID     int64     `json:"user_id"`
	Action     string    `json:"action"`
	TargetType string    `json:"target_type"`
	TargetID   int64     `json:"target_id"`
	Detail     string    `json:"detail"`
	CreatedAt  time.Time `json:"created_at"`
	Username   string    `json:"username,omitempty"`
	Nickname   string    `json:"nickname,omitempty"`
}
