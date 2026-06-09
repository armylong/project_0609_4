package repository

import (
	"database/sql"

	"project-board_zzl/domain/column/entity"
)

type ColumnRepository struct {
	db *sql.DB
}

func NewColumnRepository(db *sql.DB) *ColumnRepository {
	return &ColumnRepository{db: db}
}

func (r *ColumnRepository) Save(col *entity.Column) (int64, error) {
	result, err := r.db.Exec(`INSERT INTO columns (board_id, name, position, wip_limit) VALUES (?, ?, ?, ?)`,
		col.BoardID, col.Name, col.Position, col.WIPLimit)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *ColumnRepository) FindByID(id int64) (*entity.Column, error) {
	col := &entity.Column{}
	err := r.db.QueryRow(`SELECT id, board_id, name, position, wip_limit, created_at, updated_at FROM columns WHERE id=?`, id).
		Scan(&col.ID, &col.BoardID, &col.Name, &col.Position, &col.WIPLimit, &col.CreatedAt, &col.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return col, err
}

func (r *ColumnRepository) FindByBoardID(boardID int64) ([]*entity.Column, error) {
	rows, err := r.db.Query(`SELECT id, board_id, name, position, wip_limit, created_at, updated_at FROM columns WHERE board_id=? ORDER BY position ASC`, boardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	columns := []*entity.Column{}
	for rows.Next() {
		col := &entity.Column{}
		rows.Scan(&col.ID, &col.BoardID, &col.Name, &col.Position, &col.WIPLimit, &col.CreatedAt, &col.UpdatedAt)
		columns = append(columns, col)
	}
	return columns, nil
}

func (r *ColumnRepository) Update(col *entity.Column) error {
	_, err := r.db.Exec(`UPDATE columns SET name=?, position=?, wip_limit=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`,
		col.Name, col.Position, col.WIPLimit, col.ID)
	return err
}

func (r *ColumnRepository) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM columns WHERE id=?`, id)
	return err
}

func (r *ColumnRepository) UpdatePositions(columns []struct{ ID, Position int64 }) error {
	for _, c := range columns {
		r.db.Exec(`UPDATE columns SET position=? WHERE id=?`, c.Position, c.ID)
	}
	return nil
}
