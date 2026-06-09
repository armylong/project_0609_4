package repository

import (
	"database/sql"
	"fmt"
	"strings"

	"project-board_zzl/domain/search/entity"
)

type SearchRepository struct {
	db *sql.DB
}

func NewSearchRepository(db *sql.DB) *SearchRepository {
	return &SearchRepository{db: db}
}

func (r *SearchRepository) IndexBoard(boardID int64, title, description string) error {
	_, err := r.db.Exec(`INSERT OR REPLACE INTO search_index (board_id, target_type, target_id, title, content) VALUES (?, 'board', ?, ?, ?)`,
		boardID, boardID, title, description)
	return err
}

func (r *SearchRepository) IndexCard(boardID, cardID int64, title, description string) error {
	_, err := r.db.Exec(`INSERT OR REPLACE INTO search_index (board_id, target_type, target_id, title, content) VALUES (?, 'card', ?, ?, ?)`,
		boardID, cardID, title, description)
	return err
}

func (r *SearchRepository) RemoveFromIndex(targetType string, targetID int64) error {
	_, err := r.db.Exec(`DELETE FROM search_index WHERE target_type=? AND target_id=?`, targetType, targetID)
	return err
}

func (r *SearchRepository) Search(filter *entity.SearchFilter) (*entity.SearchResult, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PageSize <= 0 {
		filter.PageSize = 20
	}

	conditions := []string{}
	args := []interface{}{}

	if filter.BoardID > 0 {
		conditions = append(conditions, "board_id=?")
		args = append(args, filter.BoardID)
	}

	if len(filter.Types) > 0 {
		placeholders := make([]string, len(filter.Types))
		for i, t := range filter.Types {
			placeholders[i] = "?"
			args = append(args, t)
		}
		conditions = append(conditions, fmt.Sprintf("target_type IN (%s)", strings.Join(placeholders, ",")))
	}

	if filter.Keyword != "" {
		conditions = append(conditions, "(title LIKE ? OR content LIKE ?)")
		keyword := "%" + filter.Keyword + "%"
		args = append(args, keyword, keyword)
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	var total int64
	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM search_index %s", whereClause)
	r.db.QueryRow(countSQL, args...).Scan(&total)

	sortBy := "created_at"
	if filter.SortBy != "" {
		sortBy = filter.SortBy
	}
	sortOrder := "DESC"
	if filter.SortOrder != "" {
		sortOrder = strings.ToUpper(filter.SortOrder)
		if sortOrder != "ASC" && sortOrder != "DESC" {
			sortOrder = "DESC"
		}
	}

	querySQL := fmt.Sprintf("SELECT id, board_id, target_type, target_id, title, content FROM search_index %s ORDER BY %s %s LIMIT ? OFFSET ?", whereClause, sortBy, sortOrder)
	queryArgs := append(args, filter.PageSize, (filter.Page-1)*filter.PageSize)

	rows, err := r.db.Query(querySQL, queryArgs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []entity.SearchItem{}
	for rows.Next() {
		item := entity.SearchItem{}
		rows.Scan(&item.ID, &item.BoardID, &item.TargetType, &item.TargetID, &item.Title, &item.Content)
		item.Snippet = r.generateSnippet(item.Content, filter.Keyword)
		items = append(items, item)
	}

	totalPages := int(total) / filter.PageSize
	if int(total)%filter.PageSize > 0 {
		totalPages++
	}

	return &entity.SearchResult{
		Items:      items,
		Total:      total,
		Page:       filter.Page,
		PageSize:   filter.PageSize,
		TotalPages: totalPages,
	}, nil
}

func (r *SearchRepository) SearchCards(filter *entity.SearchFilter) (*entity.SearchResult, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PageSize <= 0 {
		filter.PageSize = 20
	}

	conditions := []string{"c.board_id=si.board_id", "c.id=si.target_id", "si.target_type='card'"}
	args := []interface{}{}

	if filter.BoardID > 0 {
		conditions = append(conditions, "c.board_id=?")
		args = append(args, filter.BoardID)
	}

	if filter.Keyword != "" {
		conditions = append(conditions, "(si.title LIKE ? OR si.content LIKE ?)")
		keyword := "%" + filter.Keyword + "%"
		args = append(args, keyword, keyword)
	}

	if filter.AssigneeID > 0 {
		conditions = append(conditions, "(c.assignee_id=? OR EXISTS (SELECT 1 FROM card_assignees ca WHERE ca.card_id=c.id AND ca.user_id=?))")
		args = append(args, filter.AssigneeID, filter.AssigneeID)
	}

	if filter.Status != "" {
		conditions = append(conditions, "c.status=?")
		args = append(args, filter.Status)
	}

	if filter.Priority > 0 {
		conditions = append(conditions, "c.priority=?")
		args = append(args, filter.Priority)
	}

	if filter.DueBefore != "" {
		conditions = append(conditions, "c.due_date<=?")
		args = append(args, filter.DueBefore)
	}

	if filter.DueAfter != "" {
		conditions = append(conditions, "c.due_date>=?")
		args = append(args, filter.DueAfter)
	}

	if len(filter.LabelIDs) > 0 {
		placeholders := make([]string, len(filter.LabelIDs))
		for i, id := range filter.LabelIDs {
			placeholders[i] = "?"
			args = append(args, id)
		}
		conditions = append(conditions, fmt.Sprintf("EXISTS (SELECT 1 FROM card_labels cl WHERE cl.card_id=c.id AND cl.label_id IN (%s))", strings.Join(placeholders, ",")))
	}

	whereClause := "WHERE " + strings.Join(conditions, " AND ")

	var total int64
	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM cards c, search_index si %s", whereClause)
	r.db.QueryRow(countSQL, args...).Scan(&total)

	sortBy := "c.created_at"
	if filter.SortBy == "priority" {
		sortBy = "c.priority"
	} else if filter.SortBy == "due_date" {
		sortBy = "c.due_date"
	} else if filter.SortBy == "title" {
		sortBy = "c.title"
	}
	sortOrder := "DESC"
	if filter.SortOrder == "asc" {
		sortOrder = "ASC"
	}

	querySQL := fmt.Sprintf("SELECT c.id, c.board_id, si.target_type, c.id, c.title, c.description FROM cards c, search_index si %s ORDER BY %s %s LIMIT ? OFFSET ?", whereClause, sortBy, sortOrder)
	queryArgs := append(args, filter.PageSize, (filter.Page-1)*filter.PageSize)

	rows, err := r.db.Query(querySQL, queryArgs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []entity.SearchItem{}
	for rows.Next() {
		item := entity.SearchItem{}
		rows.Scan(&item.ID, &item.BoardID, &item.TargetType, &item.TargetID, &item.Title, &item.Content)
		item.Snippet = r.generateSnippet(item.Content, filter.Keyword)
		items = append(items, item)
	}

	totalPages := int(total) / filter.PageSize
	if int(total)%filter.PageSize > 0 {
		totalPages++
	}

	return &entity.SearchResult{
		Items:      items,
		Total:      total,
		Page:       filter.Page,
		PageSize:   filter.PageSize,
		TotalPages: totalPages,
	}, nil
}

func (r *SearchRepository) generateSnippet(content, keyword string) string {
	if keyword == "" || content == "" {
		if len(content) > 200 {
			return content[:200] + "..."
		}
		return content
	}

	idx := strings.Index(strings.ToLower(content), strings.ToLower(keyword))
	if idx < 0 {
		if len(content) > 200 {
			return content[:200] + "..."
		}
		return content
	}

	start := idx - 50
	if start < 0 {
		start = 0
	}
	end := idx + len(keyword) + 50
	if end > len(content) {
		end = len(content)
	}

	snippet := content[start:end]
	if start > 0 {
		snippet = "..." + snippet
	}
	if end < len(content) {
		snippet = snippet + "..."
	}
	return snippet
}

func (r *SearchRepository) GetPopularKeywords(boardID int64, limit int) ([]string, error) {
	rows, err := r.db.Query(`SELECT title FROM search_index WHERE board_id=? ORDER BY updated_at DESC LIMIT ?`, boardID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	keywords := []string{}
	for rows.Next() {
		var title string
		rows.Scan(&title)
		if title != "" {
			keywords = append(keywords, title)
		}
	}
	return keywords, nil
}

func (r *SearchRepository) RebuildIndex(boardID int64) error {
	r.db.Exec(`DELETE FROM search_index WHERE board_id=?`, boardID)

	_, err1 := r.db.Exec(`INSERT OR REPLACE INTO search_index (board_id, target_type, target_id, title, content) SELECT id, 'board', id, name, description FROM boards WHERE id=?`, boardID)
	_, err2 := r.db.Exec(`INSERT OR REPLACE INTO search_index (board_id, target_type, target_id, title, content) SELECT board_id, 'card', id, title, description FROM cards WHERE board_id=?`, boardID)

	if err1 != nil {
		return err1
	}
	return err2
}
