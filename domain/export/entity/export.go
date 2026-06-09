package entity

import "time"

type ExportTask struct {
	ID         int64     `json:"id"`
	BoardID    int64     `json:"board_id"`
	UserID     int64     `json:"user_id"`
	Format     string    `json:"format"`
	Status     string    `json:"status"`
	FilePath   string    `json:"file_path"`
	Error      string    `json:"error"`
	StartedAt  *time.Time `json:"started_at"`
	FinishedAt *time.Time `json:"finished_at"`
	CreatedAt  time.Time  `json:"created_at"`
}

func (t *ExportTask) IsRunning() bool {
	return t.Status == "running"
}

func (t *ExportTask) IsCompleted() bool {
	return t.Status == "completed"
}

func (t *ExportTask) IsFailed() bool {
	return t.Status == "failed"
}

func (t *ExportTask) MarkRunning() {
	t.Status = "running"
	now := time.Now()
	t.StartedAt = &now
}

func (t *ExportTask) MarkCompleted(filePath string) {
	t.Status = "completed"
	t.FilePath = filePath
	now := time.Now()
	t.FinishedAt = &now
}

func (t *ExportTask) MarkFailed(errMsg string) {
	t.Status = "failed"
	t.Error = errMsg
	now := time.Now()
	t.FinishedAt = &now
}

type ExportConfig struct {
	Format       string   `json:"format"`
	IncludeCards bool     `json:"include_cards"`
	IncludeComments bool  `json:"include_comments"`
	IncludeActivities bool `json:"include_activities"`
	IncludeMembers bool   `json:"include_members"`
	IncludeLabels bool    `json:"include_labels"`
	IncludeSprints bool   `json:"include_sprints"`
	DateFrom     string   `json:"date_from"`
	DateTo       string   `json:"date_to"`
	Statuses     []string `json:"statuses"`
	Priorities   []int    `json:"priorities"`
}

func DefaultExportConfig() *ExportConfig {
	return &ExportConfig{
		Format:           "json",
		IncludeCards:     true,
		IncludeComments:  true,
		IncludeActivities: true,
		IncludeMembers:   true,
		IncludeLabels:    true,
		IncludeSprints:   true,
	}
}
