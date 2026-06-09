package repository

import (
	"database/sql"

	"project-board_zzl/domain/export/entity"
)

type ExportRepository struct {
	db *sql.DB
}

func NewExportRepository(db *sql.DB) *ExportRepository {
	return &ExportRepository{db: db}
}

func (r *ExportRepository) Save(task *entity.ExportTask) (int64, error) {
	result, err := r.db.Exec(`INSERT INTO export_tasks (board_id, user_id, format, status, file_path, error, started_at, finished_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		task.BoardID, task.UserID, task.Format, task.Status, task.FilePath, task.Error, task.StartedAt, task.FinishedAt)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *ExportRepository) FindByID(id int64) (*entity.ExportTask, error) {
	task := &entity.ExportTask{}
	err := r.db.QueryRow(`SELECT id, board_id, user_id, format, status, file_path, error, started_at, finished_at, created_at FROM export_tasks WHERE id=?`, id).
		Scan(&task.ID, &task.BoardID, &task.UserID, &task.Format, &task.Status, &task.FilePath, &task.Error, &task.StartedAt, &task.FinishedAt, &task.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return task, err
}

func (r *ExportRepository) FindByUserID(userID int64, page, pageSize int) ([]*entity.ExportTask, int64, error) {
	var total int64
	r.db.QueryRow(`SELECT COUNT(*) FROM export_tasks WHERE user_id=?`, userID).Scan(&total)

	rows, err := r.db.Query(`SELECT id, board_id, user_id, format, status, file_path, error, started_at, finished_at, created_at FROM export_tasks WHERE user_id=? ORDER BY created_at DESC LIMIT ? OFFSET ?`, userID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	tasks := []*entity.ExportTask{}
	for rows.Next() {
		task := &entity.ExportTask{}
		rows.Scan(&task.ID, &task.BoardID, &task.UserID, &task.Format, &task.Status, &task.FilePath, &task.Error, &task.StartedAt, &task.FinishedAt, &task.CreatedAt)
		tasks = append(tasks, task)
	}
	return tasks, total, nil
}

func (r *ExportRepository) FindByBoardID(boardID int64) ([]*entity.ExportTask, error) {
	rows, err := r.db.Query(`SELECT id, board_id, user_id, format, status, file_path, error, started_at, finished_at, created_at FROM export_tasks WHERE board_id=? ORDER BY created_at DESC`, boardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := []*entity.ExportTask{}
	for rows.Next() {
		task := &entity.ExportTask{}
		rows.Scan(&task.ID, &task.BoardID, &task.UserID, &task.Format, &task.Status, &task.FilePath, &task.Error, &task.StartedAt, &task.FinishedAt, &task.CreatedAt)
		tasks = append(tasks, task)
	}
	return tasks, nil
}

func (r *ExportRepository) Update(task *entity.ExportTask) error {
	_, err := r.db.Exec(`UPDATE export_tasks SET status=?, file_path=?, error=?, started_at=?, finished_at=? WHERE id=?`,
		task.Status, task.FilePath, task.Error, task.StartedAt, task.FinishedAt, task.ID)
	return err
}

func (r *ExportRepository) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM export_tasks WHERE id=?`, id)
	return err
}

func (r *ExportRepository) CleanupOldTasks(days int) (int64, error) {
	result, err := r.db.Exec(`DELETE FROM export_tasks WHERE status='completed' AND created_at < datetime('now', ?||' days')`, -days)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
