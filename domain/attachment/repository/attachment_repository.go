package repository

import (
	"database/sql"

	"project-board_zzl/domain/attachment/entity"
)

type AttachmentRepository struct {
	db *sql.DB
}

func NewAttachmentRepository(db *sql.DB) *AttachmentRepository {
	return &AttachmentRepository{db: db}
}

func (r *AttachmentRepository) Save(att *entity.Attachment) (int64, error) {
	result, err := r.db.Exec(`INSERT INTO card_attachments (card_id, user_id, filename, file_path, file_size, mime_type) VALUES (?, ?, ?, ?, ?, ?)`,
		att.CardID, att.UserID, att.Filename, att.FilePath, att.FileSize, att.MimeType)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *AttachmentRepository) FindByCardID(cardID int64) ([]*entity.Attachment, error) {
	rows, err := r.db.Query(`SELECT id, card_id, user_id, filename, file_path, file_size, mime_type, created_at FROM card_attachments WHERE card_id=? ORDER BY created_at DESC`, cardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	attachments := []*entity.Attachment{}
	for rows.Next() {
		a := &entity.Attachment{}
		rows.Scan(&a.ID, &a.CardID, &a.UserID, &a.Filename, &a.FilePath, &a.FileSize, &a.MimeType, &a.CreatedAt)
		attachments = append(attachments, a)
	}
	return attachments, nil
}

func (r *AttachmentRepository) FindByID(id int64) (*entity.Attachment, error) {
	a := &entity.Attachment{}
	err := r.db.QueryRow(`SELECT id, card_id, user_id, filename, file_path, file_size, mime_type, created_at FROM card_attachments WHERE id=?`, id).
		Scan(&a.ID, &a.CardID, &a.UserID, &a.Filename, &a.FilePath, &a.FileSize, &a.MimeType, &a.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return a, err
}

func (r *AttachmentRepository) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM card_attachments WHERE id=?`, id)
	return err
}
