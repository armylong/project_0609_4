package repository

import (
	"database/sql"

	"project-board_zzl/domain/member/entity"
)

type MemberRepository struct {
	db *sql.DB
}

func NewMemberRepository(db *sql.DB) *MemberRepository {
	return &MemberRepository{db: db}
}

func (r *MemberRepository) Save(member *entity.Member) error {
	_, err := r.db.Exec(`INSERT OR IGNORE INTO board_members (board_id, user_id, role) VALUES (?, ?, ?)`, member.BoardID, member.UserID, member.Role)
	return err
}

func (r *MemberRepository) FindByBoardID(boardID int64) ([]*entity.Member, error) {
	rows, err := r.db.Query(`SELECT bm.id, bm.board_id, bm.user_id, bm.role, bm.joined_at, u.username, u.nickname, u.avatar FROM board_members bm LEFT JOIN users u ON bm.user_id=u.id WHERE bm.board_id=?`, boardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	members := []*entity.Member{}
	for rows.Next() {
		m := &entity.Member{}
		rows.Scan(&m.ID, &m.BoardID, &m.UserID, &m.Role, &m.JoinedAt, &m.Username, &m.Nickname, &m.Avatar)
		members = append(members, m)
	}
	return members, nil
}

func (r *MemberRepository) FindByBoardAndUser(boardID, userID int64) (*entity.Member, error) {
	m := &entity.Member{}
	err := r.db.QueryRow(`SELECT id, board_id, user_id, role, joined_at FROM board_members WHERE board_id=? AND user_id=?`, boardID, userID).
		Scan(&m.ID, &m.BoardID, &m.UserID, &m.Role, &m.JoinedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return m, err
}

func (r *MemberRepository) UpdateRole(boardID, userID int64, role string) error {
	_, err := r.db.Exec(`UPDATE board_members SET role=? WHERE board_id=? AND user_id=?`, role, boardID, userID)
	return err
}

func (r *MemberRepository) Delete(boardID, userID int64) error {
	_, err := r.db.Exec(`DELETE FROM board_members WHERE board_id=? AND user_id=?`, boardID, userID)
	return err
}

func (r *MemberRepository) FindUserBoards(userID int64) ([]int64, error) {
	rows, err := r.db.Query(`SELECT board_id FROM board_members WHERE user_id=?`, userID)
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
