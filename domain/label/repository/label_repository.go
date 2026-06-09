package repository

import (
	"database/sql"

	"project-board_zzl/domain/label/entity"
)

type LabelRepository struct {
	db *sql.DB
}

func NewLabelRepository(db *sql.DB) *LabelRepository {
	return &LabelRepository{db: db}
}

func (r *LabelRepository) Save(label *entity.Label) (int64, error) {
	result, err := r.db.Exec(`INSERT INTO board_labels (board_id, name, color) VALUES (?, ?, ?)`, label.BoardID, label.Name, label.Color)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *LabelRepository) FindByID(id int64) (*entity.Label, error) {
	label := &entity.Label{}
	err := r.db.QueryRow(`SELECT id, board_id, name, color, created_at FROM board_labels WHERE id=?`, id).Scan(&label.ID, &label.BoardID, &label.Name, &label.Color, &label.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return label, err
}

func (r *LabelRepository) FindByBoardID(boardID int64) ([]*entity.Label, error) {
	rows, err := r.db.Query(`SELECT id, board_id, name, color, created_at FROM board_labels WHERE board_id=? ORDER BY id ASC`, boardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	labels := []*entity.Label{}
	for rows.Next() {
		l := &entity.Label{}
		rows.Scan(&l.ID, &l.BoardID, &l.Name, &l.Color, &l.CreatedAt)
		labels = append(labels, l)
	}
	return labels, nil
}

func (r *LabelRepository) Update(label *entity.Label) error {
	_, err := r.db.Exec(`UPDATE board_labels SET name=?, color=? WHERE id=?`, label.Name, label.Color, label.ID)
	return err
}

func (r *LabelRepository) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM board_labels WHERE id=?`, id)
	return err
}
