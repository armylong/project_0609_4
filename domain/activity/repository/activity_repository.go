package repository

import (
	"database/sql"

	"project-board_zzl/domain/activity/entity"
)

type ActivityRepository struct {
	db *sql.DB
}

func NewActivityRepository(db *sql.DB) *ActivityRepository {
	return &ActivityRepository{db: db}
}

func (r *ActivityRepository) Save(activity *entity.Activity) error {
	_, err := r.db.Exec(`INSERT INTO board_activities (board_id, user_id, action, target_type, target_id, detail) VALUES (?, ?, ?, ?, ?, ?)`,
		activity.BoardID, activity.UserID, activity.Action, activity.TargetType, activity.TargetID, activity.Detail)
	return err
}

func (r *ActivityRepository) FindByBoardID(boardID int64, page, pageSize int) ([]*entity.Activity, int64, error) {
	var total int64
	r.db.QueryRow(`SELECT COUNT(*) FROM board_activities WHERE board_id=?`, boardID).Scan(&total)

	rows, err := r.db.Query(`SELECT a.id, a.board_id, a.user_id, a.action, a.target_type, a.target_id, a.detail, a.created_at, u.username, u.nickname FROM board_activities a LEFT JOIN users u ON a.user_id=u.id WHERE a.board_id=? ORDER BY a.created_at DESC LIMIT ? OFFSET ?`, boardID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	activities := []*entity.Activity{}
	for rows.Next() {
		a := &entity.Activity{}
		rows.Scan(&a.ID, &a.BoardID, &a.UserID, &a.Action, &a.TargetType, &a.TargetID, &a.Detail, &a.CreatedAt, &a.Username, &a.Nickname)
		activities = append(activities, a)
	}
	return activities, total, nil
}

func (r *ActivityRepository) FindByUser(userID int64, page, pageSize int) ([]*entity.Activity, int64, error) {
	var total int64
	r.db.QueryRow(`SELECT COUNT(*) FROM board_activities WHERE user_id=?`, userID).Scan(&total)

	rows, err := r.db.Query(`SELECT a.id, a.board_id, a.user_id, a.action, a.target_type, a.target_id, a.detail, a.created_at, u.username, u.nickname FROM board_activities a LEFT JOIN users u ON a.user_id=u.id WHERE a.user_id=? ORDER BY a.created_at DESC LIMIT ? OFFSET ?`, userID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	activities := []*entity.Activity{}
	for rows.Next() {
		a := &entity.Activity{}
		rows.Scan(&a.ID, &a.BoardID, &a.UserID, &a.Action, &a.TargetType, &a.TargetID, &a.Detail, &a.CreatedAt, &a.Username, &a.Nickname)
		activities = append(activities, a)
	}
	return activities, total, nil
}
