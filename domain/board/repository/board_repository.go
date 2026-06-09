package repository

import (
	"database/sql"
	"fmt"

	"project-board_zzl/domain/board/entity"
)

type BoardRepository struct {
	db *sql.DB
}

func NewBoardRepository(db *sql.DB) *BoardRepository {
	return &BoardRepository{db: db}
}

func (r *BoardRepository) Save(board *entity.Board) (int64, error) {
	result, err := r.db.Exec(`INSERT INTO boards (user_id, name, description, cover, visibility, status, position) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		board.UserID, board.Name, board.Description, board.Cover, board.Visibility, board.Status, board.Position)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *BoardRepository) FindByID(id int64) (*entity.Board, error) {
	board := &entity.Board{}
	err := r.db.QueryRow(`SELECT id, user_id, name, description, cover, visibility, status, position, star_count, created_at, updated_at FROM boards WHERE id=?`, id).
		Scan(&board.ID, &board.UserID, &board.Name, &board.Description, &board.Cover, &board.Visibility, &board.Status, &board.Position, &board.StarCount, &board.CreatedAt, &board.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return board, err
}

func (r *BoardRepository) Update(board *entity.Board) error {
	_, err := r.db.Exec(`UPDATE boards SET name=?, description=?, cover=?, visibility=?, status=?, position=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`,
		board.Name, board.Description, board.Cover, board.Visibility, board.Status, board.Position, board.ID)
	return err
}

func (r *BoardRepository) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM boards WHERE id=?`, id)
	return err
}

func (r *BoardRepository) FindByUserID(userID int64, page, pageSize int) ([]*entity.Board, int64, error) {
	var total int64
	r.db.QueryRow(`SELECT COUNT(*) FROM boards WHERE user_id=? OR id IN (SELECT board_id FROM board_members WHERE user_id=?)`, userID, userID).Scan(&total)

	rows, err := r.db.Query(`SELECT id, user_id, name, description, cover, visibility, status, position, star_count, created_at, updated_at FROM boards WHERE user_id=? OR id IN (SELECT board_id FROM board_members WHERE user_id=?) ORDER BY position ASC, created_at DESC LIMIT ? OFFSET ?`, userID, userID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	boards := []*entity.Board{}
	for rows.Next() {
		b := &entity.Board{}
		rows.Scan(&b.ID, &b.UserID, &b.Name, &b.Description, &b.Cover, &b.Visibility, &b.Status, &b.Position, &b.StarCount, &b.CreatedAt, &b.UpdatedAt)
		boards = append(boards, b)
	}
	return boards, total, nil
}

func (r *BoardRepository) FindStarred(userID int64) ([]*entity.Board, error) {
	rows, err := r.db.Query(`SELECT b.id, b.user_id, b.name, b.description, b.cover, b.visibility, b.status, b.position, b.star_count, b.created_at, b.updated_at FROM boards b INNER JOIN board_stars bs ON b.id=bs.board_id WHERE bs.user_id=? ORDER BY bs.created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	boards := []*entity.Board{}
	for rows.Next() {
		b := &entity.Board{}
		rows.Scan(&b.ID, &b.UserID, &b.Name, &b.Description, &b.Cover, &b.Visibility, &b.Status, &b.Position, &b.StarCount, &b.CreatedAt, &b.UpdatedAt)
		boards = append(boards, b)
	}
	return boards, nil
}

func (r *BoardRepository) ToggleStar(userID, boardID int64) (bool, error) {
	var count int
	r.db.QueryRow(`SELECT COUNT(*) FROM board_stars WHERE user_id=? AND board_id=?`, userID, boardID).Scan(&count)
	if count > 0 {
		r.db.Exec(`DELETE FROM board_stars WHERE user_id=? AND board_id=?`, userID, boardID)
		r.db.Exec(`UPDATE boards SET star_count=star_count-1 WHERE id=? AND star_count>0`, boardID)
		return false, nil
	}
	r.db.Exec(`INSERT INTO board_stars (user_id, board_id) VALUES (?, ?)`, userID, boardID)
	r.db.Exec(`UPDATE boards SET star_count=star_count+1 WHERE id=?`, boardID)
	return true, nil
}

func (r *BoardRepository) IsStarred(userID, boardID int64) bool {
	var count int
	r.db.QueryRow(`SELECT COUNT(*) FROM board_stars WHERE user_id=? AND board_id=?`, userID, boardID).Scan(&count)
	return count > 0
}

func (r *BoardRepository) GetBoardStats(boardID int64) (map[string]interface{}, error) {
	stats := make(map[string]interface{})
	var columnCount, cardCount, memberCount int
	r.db.QueryRow(`SELECT COUNT(*) FROM columns WHERE board_id=?`, boardID).Scan(&columnCount)
	r.db.QueryRow(`SELECT COUNT(*) FROM cards WHERE board_id=?`, boardID).Scan(&cardCount)
	r.db.QueryRow(`SELECT COUNT(*) FROM board_members WHERE board_id=?`, boardID).Scan(&memberCount)
	stats["column_count"] = columnCount
	stats["card_count"] = cardCount
	stats["member_count"] = memberCount

	rows, err := r.db.Query(`SELECT status, COUNT(*) FROM cards WHERE board_id=? GROUP BY status`, boardID)
	if err == nil {
		defer rows.Close()
		statusCounts := make(map[string]int)
		for rows.Next() {
			var status string
			var count int
			rows.Scan(&status, &count)
			statusCounts[status] = count
		}
		stats["status_counts"] = statusCounts
	}
	return stats, nil
}

func (r *BoardRepository) Search(keyword string, userID int64, page, pageSize int) ([]*entity.Board, int64, error) {
	var total int64
	query := `SELECT COUNT(*) FROM boards WHERE (user_id=? OR id IN (SELECT board_id FROM board_members WHERE user_id=?) OR visibility='public') AND name LIKE ?`
	r.db.QueryRow(query, userID, userID, "%"+keyword+"%").Scan(&total)

	query = fmt.Sprintf(`SELECT id, user_id, name, description, cover, visibility, status, position, star_count, created_at, updated_at FROM boards WHERE (user_id=? OR id IN (SELECT board_id FROM board_members WHERE user_id=?) OR visibility='public') AND name LIKE ? ORDER BY created_at DESC LIMIT ? OFFSET ?`)
	rows, err := r.db.Query(query, userID, userID, "%"+keyword+"%", pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	boards := []*entity.Board{}
	for rows.Next() {
		b := &entity.Board{}
		rows.Scan(&b.ID, &b.UserID, &b.Name, &b.Description, &b.Cover, &b.Visibility, &b.Status, &b.Position, &b.StarCount, &b.CreatedAt, &b.UpdatedAt)
		boards = append(boards, b)
	}
	return boards, total, nil
}
