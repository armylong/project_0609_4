package entity

import "time"

type Member struct {
	ID       int64     `json:"id"`
	BoardID  int64     `json:"board_id"`
	UserID   int64     `json:"user_id"`
	Role     string    `json:"role"`
	JoinedAt time.Time `json:"joined_at"`
	Username string    `json:"username,omitempty"`
	Nickname string    `json:"nickname,omitempty"`
	Avatar   string    `json:"avatar,omitempty"`
}

func (m *Member) IsAdmin() bool {
	return m.Role == "owner" || m.Role == "admin"
}

func (m *Member) CanManageCards() bool {
	return m.Role == "owner" || m.Role == "admin" || m.Role == "editor"
}
