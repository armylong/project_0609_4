package repository

import (
	"database/sql"

	"project-board_zzl/domain/notification/entity"
)

type NotificationRepository struct {
	db *sql.DB
}

func NewNotificationRepository(db *sql.DB) *NotificationRepository {
	return &NotificationRepository{db: db}
}

func (r *NotificationRepository) Save(n *entity.Notification) (int64, error) {
	result, err := r.db.Exec(`INSERT INTO notifications (user_id, board_id, type, title, content, is_read, source_id, source_type) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		n.UserID, n.BoardID, n.Type, n.Title, n.Content, n.IsRead, n.SourceID, n.SourceType)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *NotificationRepository) FindByID(id int64) (*entity.Notification, error) {
	n := &entity.Notification{}
	err := r.db.QueryRow(`SELECT id, user_id, board_id, type, title, content, is_read, source_id, source_type, created_at FROM notifications WHERE id=?`, id).
		Scan(&n.ID, &n.UserID, &n.BoardID, &n.Type, &n.Title, &n.Content, &n.IsRead, &n.SourceID, &n.SourceType, &n.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return n, err
}

func (r *NotificationRepository) FindByUserID(userID int64, page, pageSize int) ([]*entity.Notification, int64, error) {
	var total int64
	r.db.QueryRow(`SELECT COUNT(*) FROM notifications WHERE user_id=?`, userID).Scan(&total)

	rows, err := r.db.Query(`SELECT id, user_id, board_id, type, title, content, is_read, source_id, source_type, created_at FROM notifications WHERE user_id=? ORDER BY created_at DESC LIMIT ? OFFSET ?`, userID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := []*entity.Notification{}
	for rows.Next() {
		n := &entity.Notification{}
		rows.Scan(&n.ID, &n.UserID, &n.BoardID, &n.Type, &n.Title, &n.Content, &n.IsRead, &n.SourceID, &n.SourceType, &n.CreatedAt)
		items = append(items, n)
	}
	return items, total, nil
}

func (r *NotificationRepository) FindUnreadByUserID(userID int64) ([]*entity.Notification, error) {
	rows, err := r.db.Query(`SELECT id, user_id, board_id, type, title, content, is_read, source_id, source_type, created_at FROM notifications WHERE user_id=? AND is_read=0 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []*entity.Notification{}
	for rows.Next() {
		n := &entity.Notification{}
		rows.Scan(&n.ID, &n.UserID, &n.BoardID, &n.Type, &n.Title, &n.Content, &n.IsRead, &n.SourceID, &n.SourceType, &n.CreatedAt)
		items = append(items, n)
	}
	return items, nil
}

func (r *NotificationRepository) MarkAsRead(id int64) error {
	_, err := r.db.Exec(`UPDATE notifications SET is_read=1 WHERE id=?`, id)
	return err
}

func (r *NotificationRepository) MarkAllAsRead(userID int64) error {
	_, err := r.db.Exec(`UPDATE notifications SET is_read=1 WHERE user_id=? AND is_read=0`, userID)
	return err
}

func (r *NotificationRepository) GetUnreadCount(userID int64) (int64, error) {
	var count int64
	err := r.db.QueryRow(`SELECT COUNT(*) FROM notifications WHERE user_id=? AND is_read=0`, userID).Scan(&count)
	return count, err
}

func (r *NotificationRepository) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM notifications WHERE id=?`, id)
	return err
}

func (r *NotificationRepository) DeleteByUserID(userID int64) error {
	_, err := r.db.Exec(`DELETE FROM notifications WHERE user_id=?`, userID)
	return err
}

func (r *NotificationRepository) FindByBoardID(boardID int64, page, pageSize int) ([]*entity.Notification, int64, error) {
	var total int64
	r.db.QueryRow(`SELECT COUNT(*) FROM notifications WHERE board_id=?`, boardID).Scan(&total)

	rows, err := r.db.Query(`SELECT id, user_id, board_id, type, title, content, is_read, source_id, source_type, created_at FROM notifications WHERE board_id=? ORDER BY created_at DESC LIMIT ? OFFSET ?`, boardID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := []*entity.Notification{}
	for rows.Next() {
		n := &entity.Notification{}
		rows.Scan(&n.ID, &n.UserID, &n.BoardID, &n.Type, &n.Title, &n.Content, &n.IsRead, &n.SourceID, &n.SourceType, &n.CreatedAt)
		items = append(items, n)
	}
	return items, total, nil
}

func (r *NotificationRepository) SavePreference(pref *entity.NotificationPreference) error {
	_, err := r.db.Exec(`INSERT OR REPLACE INTO notification_preferences (user_id, card_assigned, card_due_soon, card_commented, card_moved, board_member_added, board_member_removed, sprint_started, sprint_completed, daily_digest, weekly_digest, email_notification, in_app_notification) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		pref.UserID, pref.CardAssigned, pref.CardDueSoon, pref.CardCommented, pref.CardMoved, pref.BoardMemberAdded, pref.BoardMemberRemoved, pref.SprintStarted, pref.SprintCompleted, pref.DailyDigest, pref.WeeklyDigest, pref.EmailNotification, pref.InAppNotification)
	return err
}

func (r *NotificationRepository) FindPreferenceByUserID(userID int64) (*entity.NotificationPreference, error) {
	pref := &entity.NotificationPreference{}
	err := r.db.QueryRow(`SELECT id, user_id, card_assigned, card_due_soon, card_commented, card_moved, board_member_added, board_member_removed, sprint_started, sprint_completed, daily_digest, weekly_digest, email_notification, in_app_notification FROM notification_preferences WHERE user_id=?`, userID).
		Scan(&pref.ID, &pref.UserID, &pref.CardAssigned, &pref.CardDueSoon, &pref.CardCommented, &pref.CardMoved, &pref.BoardMemberAdded, &pref.BoardMemberRemoved, &pref.SprintStarted, &pref.SprintCompleted, &pref.DailyDigest, &pref.WeeklyDigest, &pref.EmailNotification, &pref.InAppNotification)
	if err == sql.ErrNoRows {
		return entity.DefaultNotificationPreference(userID), nil
	}
	return pref, err
}

func (r *NotificationRepository) FindByTypeAndSource(nType string, sourceID int64) ([]*entity.Notification, error) {
	rows, err := r.db.Query(`SELECT id, user_id, board_id, type, title, content, is_read, source_id, source_type, created_at FROM notifications WHERE type=? AND source_id=?`, nType, sourceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []*entity.Notification{}
	for rows.Next() {
		n := &entity.Notification{}
		rows.Scan(&n.ID, &n.UserID, &n.BoardID, &n.Type, &n.Title, &n.Content, &n.IsRead, &n.SourceID, &n.SourceType, &n.CreatedAt)
		items = append(items, n)
	}
	return items, nil
}

func (r *NotificationRepository) CleanupOldNotifications(days int) (int64, error) {
	result, err := r.db.Exec(`DELETE FROM notifications WHERE is_read=1 AND created_at < datetime('now', ?||' days')`, -days)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
