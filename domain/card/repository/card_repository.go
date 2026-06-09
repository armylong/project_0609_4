package repository

import (
	"database/sql"
	"time"

	"project-board_zzl/domain/card/entity"
)

type CardLabel struct {
	ID        int64     `json:"id"`
	BoardID   int64     `json:"board_id"`
	Name      string    `json:"name"`
	Color     string    `json:"color"`
	CreatedAt time.Time `json:"created_at"`
}

type CardRepository struct {
	db *sql.DB
}

func NewCardRepository(db *sql.DB) *CardRepository {
	return &CardRepository{db: db}
}

func (r *CardRepository) Save(card *entity.Card) (int64, error) {
	result, err := r.db.Exec(`INSERT INTO cards (board_id, column_id, title, description, assignee_id, creator_id, priority, position, due_date, start_date, estimated_hours, card_type, status) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		card.BoardID, card.ColumnID, card.Title, card.Description, card.AssigneeID, card.CreatorID, card.Priority, card.Position, card.DueDate, card.StartDate, card.EstimatedHours, card.CardType, card.Status)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *CardRepository) FindByID(id int64) (*entity.Card, error) {
	card := &entity.Card{}
	err := r.db.QueryRow(`SELECT id, board_id, column_id, title, description, assignee_id, creator_id, priority, position, due_date, start_date, estimated_hours, spent_hours, card_type, status, completed_at, created_at, updated_at FROM cards WHERE id=?`, id).
		Scan(&card.ID, &card.BoardID, &card.ColumnID, &card.Title, &card.Description, &card.AssigneeID, &card.CreatorID, &card.Priority, &card.Position, &card.DueDate, &card.StartDate, &card.EstimatedHours, &card.SpentHours, &card.CardType, &card.Status, &card.CompletedAt, &card.CreatedAt, &card.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return card, err
}

func (r *CardRepository) FindByColumnID(columnID int64) ([]*entity.Card, error) {
	rows, err := r.db.Query(`SELECT id, board_id, column_id, title, description, assignee_id, creator_id, priority, position, due_date, start_date, estimated_hours, spent_hours, card_type, status, completed_at, created_at, updated_at FROM cards WHERE column_id=? ORDER BY position ASC`, columnID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	cards := []*entity.Card{}
	for rows.Next() {
		card := &entity.Card{}
		rows.Scan(&card.ID, &card.BoardID, &card.ColumnID, &card.Title, &card.Description, &card.AssigneeID, &card.CreatorID, &card.Priority, &card.Position, &card.DueDate, &card.StartDate, &card.EstimatedHours, &card.SpentHours, &card.CardType, &card.Status, &card.CompletedAt, &card.CreatedAt, &card.UpdatedAt)
		cards = append(cards, card)
	}
	return cards, nil
}

func (r *CardRepository) FindByBoardID(boardID int64, page, pageSize int) ([]*entity.Card, int64, error) {
	var total int64
	r.db.QueryRow(`SELECT COUNT(*) FROM cards WHERE board_id=?`, boardID).Scan(&total)

	rows, err := r.db.Query(`SELECT id, board_id, column_id, title, description, assignee_id, creator_id, priority, position, due_date, start_date, estimated_hours, spent_hours, card_type, status, completed_at, created_at, updated_at FROM cards WHERE board_id=? ORDER BY position ASC LIMIT ? OFFSET ?`, boardID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	cards := []*entity.Card{}
	for rows.Next() {
		card := &entity.Card{}
		rows.Scan(&card.ID, &card.BoardID, &card.ColumnID, &card.Title, &card.Description, &card.AssigneeID, &card.CreatorID, &card.Priority, &card.Position, &card.DueDate, &card.StartDate, &card.EstimatedHours, &card.SpentHours, &card.CardType, &card.Status, &card.CompletedAt, &card.CreatedAt, &card.UpdatedAt)
		cards = append(cards, card)
	}
	return cards, total, nil
}

func (r *CardRepository) Update(card *entity.Card) error {
	_, err := r.db.Exec(`UPDATE cards SET column_id=?, title=?, description=?, assignee_id=?, priority=?, position=?, due_date=?, start_date=?, estimated_hours=?, spent_hours=?, card_type=?, status=?, completed_at=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`,
		card.ColumnID, card.Title, card.Description, card.AssigneeID, card.Priority, card.Position, card.DueDate, card.StartDate, card.EstimatedHours, card.SpentHours, card.CardType, card.Status, card.CompletedAt, card.ID)
	return err
}

func (r *CardRepository) Delete(id int64) error {
	_, err := r.db.Exec(`DELETE FROM cards WHERE id=?`, id)
	return err
}

func (r *CardRepository) MoveCard(cardID, columnID int64, position int) error {
	_, err := r.db.Exec(`UPDATE cards SET column_id=?, position=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`, columnID, position, cardID)
	return err
}

func (r *CardRepository) AddLabel(cardID, labelID int64) error {
	_, err := r.db.Exec(`INSERT OR IGNORE INTO card_labels (card_id, label_id) VALUES (?, ?)`, cardID, labelID)
	return err
}

func (r *CardRepository) RemoveLabel(cardID, labelID int64) error {
	_, err := r.db.Exec(`DELETE FROM card_labels WHERE card_id=? AND label_id=?`, cardID, labelID)
	return err
}

func (r *CardRepository) AddAssignee(cardID, userID int64) error {
	_, err := r.db.Exec(`INSERT OR IGNORE INTO card_assignees (card_id, user_id) VALUES (?, ?)`, cardID, userID)
	return err
}

func (r *CardRepository) RemoveAssignee(cardID, userID int64) error {
	_, err := r.db.Exec(`DELETE FROM card_assignees WHERE card_id=? AND user_id=?`, cardID, userID)
	return err
}

func (r *CardRepository) GetCardLabels(cardID int64) ([]*CardLabel, error) {
	rows, err := r.db.Query(`SELECT l.id, l.board_id, l.name, l.color, l.created_at FROM board_labels l INNER JOIN card_labels cl ON l.id=cl.label_id WHERE cl.card_id=?`, cardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	labels := []*CardLabel{}
	for rows.Next() {
		l := &CardLabel{}
		rows.Scan(&l.ID, &l.BoardID, &l.Name, &l.Color, &l.CreatedAt)
		labels = append(labels, l)
	}
	return labels, nil
}

func (r *CardRepository) GetCardAssignees(cardID int64) ([]*entity.CardAssignee, error) {
	rows, err := r.db.Query(`SELECT card_id, user_id FROM card_assignees WHERE card_id=?`, cardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	assignees := []*entity.CardAssignee{}
	for rows.Next() {
		a := &entity.CardAssignee{}
		rows.Scan(&a.CardID, &a.UserID)
		assignees = append(assignees, a)
	}
	return assignees, nil
}

func (r *CardRepository) FindOverdueCards(boardID int64) ([]*entity.Card, error) {
	rows, err := r.db.Query(`SELECT id, board_id, column_id, title, description, assignee_id, creator_id, priority, position, due_date, start_date, estimated_hours, spent_hours, card_type, status, completed_at, created_at, updated_at FROM cards WHERE board_id=? AND due_date < CURRENT_TIMESTAMP AND status != 'done' ORDER BY due_date ASC`, boardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	cards := []*entity.Card{}
	for rows.Next() {
		card := &entity.Card{}
		rows.Scan(&card.ID, &card.BoardID, &card.ColumnID, &card.Title, &card.Description, &card.AssigneeID, &card.CreatorID, &card.Priority, &card.Position, &card.DueDate, &card.StartDate, &card.EstimatedHours, &card.SpentHours, &card.CardType, &card.Status, &card.CompletedAt, &card.CreatedAt, &card.UpdatedAt)
		cards = append(cards, card)
	}
	return cards, nil
}

func (r *CardRepository) FindByAssignee(userID int64, page, pageSize int) ([]*entity.Card, int64, error) {
	var total int64
	r.db.QueryRow(`SELECT COUNT(*) FROM cards WHERE assignee_id=? OR id IN (SELECT card_id FROM card_assignees WHERE user_id=?)`, userID, userID).Scan(&total)

	rows, err := r.db.Query(`SELECT id, board_id, column_id, title, description, assignee_id, creator_id, priority, position, due_date, start_date, estimated_hours, spent_hours, card_type, status, completed_at, created_at, updated_at FROM cards WHERE assignee_id=? OR id IN (SELECT card_id FROM card_assignees WHERE user_id=?) ORDER BY updated_at DESC LIMIT ? OFFSET ?`, userID, userID, pageSize, (page-1)*pageSize)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	cards := []*entity.Card{}
	for rows.Next() {
		card := &entity.Card{}
		rows.Scan(&card.ID, &card.BoardID, &card.ColumnID, &card.Title, &card.Description, &card.AssigneeID, &card.CreatorID, &card.Priority, &card.Position, &card.DueDate, &card.StartDate, &card.EstimatedHours, &card.SpentHours, &card.CardType, &card.Status, &card.CompletedAt, &card.CreatedAt, &card.UpdatedAt)
		cards = append(cards, card)
	}
	return cards, total, nil
}
