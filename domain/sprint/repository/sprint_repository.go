package repository

import (
	"database/sql"

	"project-board_zzl/domain/sprint/entity"
)

type SprintRepository struct {
	db *sql.DB
}

func NewSprintRepository(db *sql.DB) *SprintRepository {
	return &SprintRepository{db: db}
}

func (r *SprintRepository) Save(sprint *entity.Sprint) (int64, error) {
	result, err := r.db.Exec(`INSERT INTO sprints (board_id, name, goal, status, start_date, end_date) VALUES (?, ?, ?, ?, ?, ?)`,
		sprint.BoardID, sprint.Name, sprint.Goal, sprint.Status, sprint.StartDate, sprint.EndDate)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *SprintRepository) FindByID(id int64) (*entity.Sprint, error) {
	s := &entity.Sprint{}
	err := r.db.QueryRow(`SELECT id, board_id, name, goal, status, start_date, end_date, created_at, updated_at FROM sprints WHERE id=?`, id).
		Scan(&s.ID, &s.BoardID, &s.Name, &s.Goal, &s.Status, &s.StartDate, &s.EndDate, &s.CreatedAt, &s.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return s, err
}

func (r *SprintRepository) FindByBoardID(boardID int64) ([]*entity.Sprint, error) {
	rows, err := r.db.Query(`SELECT id, board_id, name, goal, status, start_date, end_date, created_at, updated_at FROM sprints WHERE board_id=? ORDER BY created_at DESC`, boardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	sprints := []*entity.Sprint{}
	for rows.Next() {
		s := &entity.Sprint{}
		rows.Scan(&s.ID, &s.BoardID, &s.Name, &s.Goal, &s.Status, &s.StartDate, &s.EndDate, &s.CreatedAt, &s.UpdatedAt)
		sprints = append(sprints, s)
	}
	return sprints, nil
}

func (r *SprintRepository) Update(sprint *entity.Sprint) error {
	_, err := r.db.Exec(`UPDATE sprints SET name=?, goal=?, status=?, start_date=?, end_date=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`,
		sprint.Name, sprint.Goal, sprint.Status, sprint.StartDate, sprint.EndDate, sprint.ID)
	return err
}

func (r *SprintRepository) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM sprints WHERE id=?`, id)
	return err
}

func (r *SprintRepository) AddCard(sprintID, cardID int64) error {
	_, err := r.db.Exec(`INSERT OR IGNORE INTO sprint_cards (sprint_id, card_id) VALUES (?, ?)`, sprintID, cardID)
	return err
}

func (r *SprintRepository) RemoveCard(sprintID, cardID int64) error {
	_, err := r.db.Exec(`DELETE FROM sprint_cards WHERE sprint_id=? AND card_id=?`, sprintID, cardID)
	return err
}

func (r *SprintRepository) GetSprintCards(sprintID int64) ([]int64, error) {
	rows, err := r.db.Query(`SELECT card_id FROM sprint_cards WHERE sprint_id=?`, sprintID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ids := []int64{}
	for rows.Next() {
		var id int64
		rows.Scan(&id)
		ids = append(ids, id)
	}
	return ids, nil
}

func (r *SprintRepository) FindActiveByBoardID(boardID int64) (*entity.Sprint, error) {
	s := &entity.Sprint{}
	err := r.db.QueryRow(`SELECT id, board_id, name, goal, status, start_date, end_date, created_at, updated_at FROM sprints WHERE board_id=? AND status='active' LIMIT 1`, boardID).
		Scan(&s.ID, &s.BoardID, &s.Name, &s.Goal, &s.Status, &s.StartDate, &s.EndDate, &s.CreatedAt, &s.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return s, err
}
