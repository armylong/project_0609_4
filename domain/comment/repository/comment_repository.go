package repository

import (
	"database/sql"

	"project-board_zzl/domain/comment/entity"
)

type CommentRepository struct {
	db *sql.DB
}

func NewCommentRepository(db *sql.DB) *CommentRepository {
	return &CommentRepository{db: db}
}

func (r *CommentRepository) Save(comment *entity.Comment) (int64, error) {
	result, err := r.db.Exec(`INSERT INTO card_comments (card_id, user_id, content) VALUES (?, ?, ?)`, comment.CardID, comment.UserID, comment.Content)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *CommentRepository) FindByCardID(cardID int64, page, pageSize int) ([]*entity.Comment, int64, error) {
	var total int64
	r.db.QueryRow(`SELECT COUNT(*) FROM card_comments WHERE card_id=?`, cardID).Scan(&total)

	rows, err := r.db.Query(`SELECT c.id, c.card_id, c.user_id, c.content, c.created_at, c.updated_at, u.username, u.nickname, u.avatar FROM card_comments c LEFT JOIN users u ON c.user_id=u.id WHERE c.card_id=? ORDER BY c.created_at ASC LIMIT ? OFFSET ?`, cardID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	comments := []*entity.Comment{}
	for rows.Next() {
		c := &entity.Comment{}
		rows.Scan(&c.ID, &c.CardID, &c.UserID, &c.Content, &c.CreatedAt, &c.UpdatedAt, &c.Username, &c.Nickname, &c.Avatar)
		comments = append(comments, c)
	}
	return comments, total, nil
}

func (r *CommentRepository) Update(comment *entity.Comment) error {
	_, err := r.db.Exec(`UPDATE card_comments SET content=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`, comment.Content, comment.ID)
	return err
}

func (r *CommentRepository) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM card_comments WHERE id=?`, id)
	return err
}
