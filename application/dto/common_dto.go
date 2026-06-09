package dto

import "time"

type LabelDTO struct {
	ID        int64     `json:"id"`
	BoardID   int64     `json:"board_id"`
	Name      string    `json:"name"`
	Color     string    `json:"color"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateLabelRequest struct {
	Name  string `json:"name" binding:"required,max=64"`
	Color string `json:"color"`
}

type UpdateLabelRequest struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

type MemberDTO struct {
	ID       int64     `json:"id"`
	BoardID  int64     `json:"board_id"`
	UserID   int64     `json:"user_id"`
	Role     string    `json:"role"`
	JoinedAt time.Time `json:"joined_at"`
	Username string    `json:"username,omitempty"`
	Nickname string    `json:"nickname,omitempty"`
	Avatar   string    `json:"avatar,omitempty"`
}

type AddMemberRequest struct {
	UserID int64  `json:"user_id" binding:"required"`
	Role   string `json:"role"`
}

type UpdateMemberRoleRequest struct {
	Role string `json:"role" binding:"required,oneof=admin editor viewer"`
}

type CommentDTO struct {
	ID        int64     `json:"id"`
	CardID    int64     `json:"card_id"`
	UserID    int64     `json:"user_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Username  string    `json:"username,omitempty"`
	Nickname  string    `json:"nickname,omitempty"`
	Avatar    string    `json:"avatar,omitempty"`
}

type CreateCommentRequest struct {
	Content string `json:"content" binding:"required"`
}

type AttachmentDTO struct {
	ID        int64     `json:"id"`
	CardID    int64     `json:"card_id"`
	UserID    int64     `json:"user_id"`
	Filename  string    `json:"filename"`
	FilePath  string    `json:"-"`
	FileSize  int64     `json:"file_size"`
	MimeType  string    `json:"mime_type"`
	CreatedAt time.Time `json:"created_at"`
}

type ChecklistDTO struct {
	ID            int64              `json:"id"`
	CardID        int64              `json:"card_id"`
	Title         string             `json:"title"`
	Position      int                `json:"position"`
	CompletionRate float64           `json:"completion_rate"`
	Items         []*ChecklistItemDTO `json:"items,omitempty"`
}

type ChecklistItemDTO struct {
	ID          int64  `json:"id"`
	ChecklistID int64  `json:"checklist_id"`
	Content     string `json:"content"`
	IsChecked   bool   `json:"is_checked"`
	Position    int    `json:"position"`
}

type CreateChecklistRequest struct {
	Title    string `json:"title" binding:"required,max=128"`
	Position *int   `json:"position"`
}

type CreateChecklistItemRequest struct {
	Content  string `json:"content" binding:"required"`
	Position *int   `json:"position"`
}

type ActivityDTO struct {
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

type SprintDTO struct {
	ID        int64      `json:"id"`
	BoardID   int64      `json:"board_id"`
	Name      string     `json:"name"`
	Goal      string     `json:"goal"`
	Status    string     `json:"status"`
	StartDate *time.Time `json:"start_date"`
	EndDate   *time.Time `json:"end_date"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type CreateSprintRequest struct {
	Name     string     `json:"name" binding:"required,max=128"`
	Goal     string     `json:"goal"`
	StartDate *time.Time `json:"start_date"`
	EndDate   *time.Time `json:"end_date"`
}

type UpdateSprintRequest struct {
	Name     string     `json:"name"`
	Goal     string     `json:"goal"`
	StartDate *time.Time `json:"start_date"`
	EndDate   *time.Time `json:"end_date"`
}

type SprintCardRequest struct {
	CardID int64 `json:"card_id" binding:"required"`
}

type PaginatedResponse struct {
	Data       interface{} `json:"data"`
	Total      int64       `json:"total"`
	Page       int         `json:"page"`
	PageSize   int         `json:"page_size"`
	TotalPages int         `json:"total_pages"`
}
