package entity

import "time"

type Checklist struct {
	ID        int64     `json:"id"`
	CardID    int64     `json:"card_id"`
	Title     string    `json:"title"`
	Position  int       `json:"position"`
	CreatedAt time.Time `json:"created_at"`
	Items     []*ChecklistItem `json:"items,omitempty"`
}

func (c *Checklist) CompletionRate() float64 {
	if len(c.Items) == 0 {
		return 0
	}
	checked := 0
	for _, item := range c.Items {
		if item.IsChecked {
			checked++
		}
	}
	return float64(checked) / float64(len(c.Items)) * 100
}

type ChecklistItem struct {
	ID          int64     `json:"id"`
	ChecklistID int64     `json:"checklist_id"`
	Content     string    `json:"content"`
	IsChecked   bool      `json:"is_checked"`
	Position    int       `json:"position"`
	CreatedAt   time.Time `json:"created_at"`
}
