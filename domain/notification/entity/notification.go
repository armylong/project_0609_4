package entity

import "time"

type Notification struct {
	ID         int64     `json:"id"`
	UserID     int64     `json:"user_id"`
	BoardID    int64     `json:"board_id"`
	Type       string    `json:"type"`
	Title      string    `json:"title"`
	Content    string    `json:"content"`
	IsRead     bool      `json:"is_read"`
	SourceID   int64     `json:"source_id"`
	SourceType string    `json:"source_type"`
	CreatedAt  time.Time `json:"created_at"`
}

func (n *Notification) MarkAsRead() {
	n.IsRead = true
}

func NewNotification(userID, boardID int64, nType, title, content string) *Notification {
	return &Notification{
		UserID:  userID,
		BoardID: boardID,
		Type:    nType,
		Title:   title,
		Content: content,
		IsRead:  false,
	}
}

type NotificationPreference struct {
	ID                      int64 `json:"id"`
	UserID                  int64 `json:"user_id"`
	CardAssigned            bool  `json:"card_assigned"`
	CardDueSoon             bool  `json:"card_due_soon"`
	CardCommented           bool  `json:"card_commented"`
	CardMoved               bool  `json:"card_moved"`
	BoardMemberAdded        bool  `json:"board_member_added"`
	BoardMemberRemoved      bool  `json:"board_member_removed"`
	SprintStarted           bool  `json:"sprint_started"`
	SprintCompleted         bool  `json:"sprint_completed"`
	DailyDigest             bool  `json:"daily_digest"`
	WeeklyDigest            bool  `json:"weekly_digest"`
	EmailNotification       bool  `json:"email_notification"`
	InAppNotification       bool  `json:"in_app_notification"`
}

func DefaultNotificationPreference(userID int64) *NotificationPreference {
	return &NotificationPreference{
		UserID:             userID,
		CardAssigned:       true,
		CardDueSoon:        true,
		CardCommented:      true,
		CardMoved:          true,
		BoardMemberAdded:   true,
		BoardMemberRemoved: true,
		SprintStarted:      true,
		SprintCompleted:    true,
		DailyDigest:        false,
		WeeklyDigest:       false,
		EmailNotification:  false,
		InAppNotification:  true,
	}
}
