package entity

import "time"

type Sprint struct {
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

func (s *Sprint) IsActive() bool {
	return s.Status == "active"
}

func (s *Sprint) CanStart() bool {
	return s.Status == "planning"
}

func (s *Sprint) CanComplete() bool {
	return s.Status == "active"
}

func (s *Sprint) Start() {
	s.Status = "active"
	now := time.Now()
	s.StartDate = &now
}

func (s *Sprint) Complete() {
	s.Status = "completed"
	now := time.Now()
	s.EndDate = &now
}
