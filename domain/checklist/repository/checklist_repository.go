package repository

import (
	"database/sql"

	"project-board_zzl/domain/checklist/entity"
)

type ChecklistRepository struct {
	db *sql.DB
}

func NewChecklistRepository(db *sql.DB) *ChecklistRepository {
	return &ChecklistRepository{db: db}
}

func (r *ChecklistRepository) Save(checklist *entity.Checklist) (int64, error) {
	result, err := r.db.Exec(`INSERT INTO card_checklists (card_id, title, position) VALUES (?, ?, ?)`, checklist.CardID, checklist.Title, checklist.Position)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *ChecklistRepository) FindByCardID(cardID int64) ([]*entity.Checklist, error) {
	rows, err := r.db.Query(`SELECT id, card_id, title, position, created_at FROM card_checklists WHERE card_id=? ORDER BY position ASC`, cardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	checklists := []*entity.Checklist{}
	for rows.Next() {
		c := &entity.Checklist{}
		rows.Scan(&c.ID, &c.CardID, &c.Title, &c.Position, &c.CreatedAt)
		c.Items, _ = r.FindItemsByChecklistID(c.ID)
		checklists = append(checklists, c)
	}
	return checklists, nil
}

func (r *ChecklistRepository) FindByID(id int64) (*entity.Checklist, error) {
	c := &entity.Checklist{}
	err := r.db.QueryRow(`SELECT id, card_id, title, position, created_at FROM card_checklists WHERE id=?`, id).Scan(&c.ID, &c.CardID, &c.Title, &c.Position, &c.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return c, err
}

func (r *ChecklistRepository) Update(checklist *entity.Checklist) error {
	_, err := r.db.Exec(`UPDATE card_checklists SET title=?, position=? WHERE id=?`, checklist.Title, checklist.Position, checklist.ID)
	return err
}

func (r *ChecklistRepository) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM card_checklists WHERE id=?`, id)
	return err
}

func (r *ChecklistRepository) SaveItem(item *entity.ChecklistItem) (int64, error) {
	result, err := r.db.Exec(`INSERT INTO checklist_items (checklist_id, content, is_checked, position) VALUES (?, ?, ?, ?)`, item.ChecklistID, item.Content, item.IsChecked, item.Position)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *ChecklistRepository) FindItemsByChecklistID(checklistID int64) ([]*entity.ChecklistItem, error) {
	rows, err := r.db.Query(`SELECT id, checklist_id, content, is_checked, position, created_at FROM checklist_items WHERE checklist_id=? ORDER BY position ASC`, checklistID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []*entity.ChecklistItem{}
	for rows.Next() {
		item := &entity.ChecklistItem{}
		rows.Scan(&item.ID, &item.ChecklistID, &item.Content, &item.IsChecked, &item.Position, &item.CreatedAt)
		items = append(items, item)
	}
	return items, nil
}

func (r *ChecklistRepository) UpdateItem(item *entity.ChecklistItem) error {
	_, err := r.db.Exec(`UPDATE checklist_items SET content=?, is_checked=?, position=? WHERE id=?`, item.Content, item.IsChecked, item.Position, item.ID)
	return err
}

func (r *ChecklistRepository) DeleteItem(id int64) error {
	_, err := r.db.Exec(`DELETE FROM checklist_items WHERE id=?`, id)
	return err
}
