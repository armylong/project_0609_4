package entity

import "time"

type SearchIndex struct {
	ID         int64     `json:"id"`
	BoardID    int64     `json:"board_id"`
	TargetType string    `json:"target_type"`
	TargetID   int64     `json:"target_id"`
	Title      string    `json:"title"`
	Content    string    `json:"content"`
	Tags       string    `json:"tags"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type SearchFilter struct {
	BoardID    int64    `json:"board_id"`
	Types      []string `json:"types"`
	Keyword    string   `json:"keyword"`
	AssigneeID int64    `json:"assignee_id"`
	LabelIDs   []int64  `json:"label_ids"`
	Status     string   `json:"status"`
	Priority   int      `json:"priority"`
	DueBefore  string   `json:"due_before"`
	DueAfter   string   `json:"due_after"`
	SortBy     string   `json:"sort_by"`
	SortOrder  string   `json:"sort_order"`
	Page       int      `json:"page"`
	PageSize   int      `json:"page_size"`
}

type SearchResult struct {
	Items      []SearchItem `json:"items"`
	Total      int64        `json:"total"`
	Page       int          `json:"page"`
	PageSize   int          `json:"page_size"`
	TotalPages int          `json:"total_pages"`
}

type SearchItem struct {
	ID         int64  `json:"id"`
	BoardID    int64  `json:"board_id"`
	TargetType string `json:"target_type"`
	TargetID   int64  `json:"target_id"`
	Title      string `json:"title"`
	Content    string `json:"content"`
	Snippet    string `json:"snippet"`
}
