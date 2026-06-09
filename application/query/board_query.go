package query

import (
	"database/sql"
	"math"

	"project-board_zzl/application/dto"
	boardRepo "project-board_zzl/domain/board/repository"
	cardEntity "project-board_zzl/domain/card/entity"
	cardRepo "project-board_zzl/domain/card/repository"
	columnRepo "project-board_zzl/domain/column/repository"
	commentRepo "project-board_zzl/domain/comment/repository"
	labelRepo "project-board_zzl/domain/label/repository"
	memberRepo "project-board_zzl/domain/member/repository"
)

type BoardQuery struct {
	db         *sql.DB
	boardRepo  *boardRepo.BoardRepository
	columnRepo *columnRepo.ColumnRepository
	cardRepo   *cardRepo.CardRepository
	labelRepo  *labelRepo.LabelRepository
	memberRepo *memberRepo.MemberRepository
	commentRepo *commentRepo.CommentRepository
}

func NewBoardQuery(db *sql.DB, boardRepo *boardRepo.BoardRepository, columnRepo *columnRepo.ColumnRepository, cardRepo *cardRepo.CardRepository, labelRepo *labelRepo.LabelRepository, memberRepo *memberRepo.MemberRepository, commentRepo *commentRepo.CommentRepository) *BoardQuery {
	return &BoardQuery{db: db, boardRepo: boardRepo, columnRepo: columnRepo, cardRepo: cardRepo, labelRepo: labelRepo, memberRepo: memberRepo, commentRepo: commentRepo}
}

func (q *BoardQuery) GetBoard(boardID, userID int64) (*dto.BoardDTO, error) {
	board, err := q.boardRepo.FindByID(boardID)
	if err != nil {
		return nil, err
	}
	if board == nil {
		return nil, nil
	}

	result := &dto.BoardDTO{
		ID:          board.ID,
		UserID:      board.UserID,
		Name:        board.Name,
		Description: board.Description,
		Cover:       board.Cover,
		Visibility:  board.Visibility,
		Status:      board.Status,
		Position:    board.Position,
		StarCount:   board.StarCount,
		IsStarred:   q.boardRepo.IsStarred(userID, boardID),
		CreatedAt:   board.CreatedAt,
		UpdatedAt:   board.UpdatedAt,
	}

	members, _ := q.memberRepo.FindByBoardID(boardID)
	for _, m := range members {
		result.Members = append(result.Members, &dto.MemberDTO{
			ID: m.ID, BoardID: m.BoardID, UserID: m.UserID,
			Role: m.Role, JoinedAt: m.JoinedAt,
			Username: m.Username, Nickname: m.Nickname, Avatar: m.Avatar,
		})
	}

	labels, _ := q.labelRepo.FindByBoardID(boardID)
	for _, l := range labels {
		result.Labels = append(result.Labels, &dto.LabelDTO{
			ID: l.ID, BoardID: l.BoardID, Name: l.Name, Color: l.Color, CreatedAt: l.CreatedAt,
		})
	}

	columns, _ := q.columnRepo.FindByBoardID(boardID)
	for _, col := range columns {
		colDTO := &dto.ColumnDTO{
			ID: col.ID, BoardID: col.BoardID, Name: col.Name,
			Position: col.Position, WIPLimit: col.WIPLimit,
			CreatedAt: col.CreatedAt, UpdatedAt: col.UpdatedAt,
		}

		cards, _ := q.cardRepo.FindByColumnID(col.ID)
		for _, card := range cards {
			cardDTO := q.cardToDTO(card)
			cardLabels, _ := q.cardRepo.GetCardLabels(card.ID)
			for _, l := range cardLabels {
				cardDTO.Labels = append(cardDTO.Labels, &dto.LabelDTO{
					ID: l.ID, BoardID: l.BoardID, Name: l.Name, Color: l.Color, CreatedAt: l.CreatedAt,
				})
			}
			colDTO.Cards = append(colDTO.Cards, cardDTO)
		}

		result.Columns = append(result.Columns, colDTO)
	}

	return result, nil
}

func (q *BoardQuery) ListBoards(userID int64, page, pageSize int) (*dto.PaginatedResponse, error) {
	boards, total, err := q.boardRepo.FindByUserID(userID, page, pageSize)
	if err != nil {
		return nil, err
	}

	items := []*dto.BoardDTO{}
	for _, b := range boards {
		items = append(items, &dto.BoardDTO{
			ID: b.ID, UserID: b.UserID, Name: b.Name, Description: b.Description,
			Cover: b.Cover, Visibility: b.Visibility, Status: b.Status,
			Position: b.Position, StarCount: b.StarCount,
			IsStarred: q.boardRepo.IsStarred(userID, b.ID),
			CreatedAt: b.CreatedAt, UpdatedAt: b.UpdatedAt,
		})
	}

	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))
	return &dto.PaginatedResponse{
		Data: items, Total: total, Page: page, PageSize: pageSize, TotalPages: totalPages,
	}, nil
}

func (q *BoardQuery) GetStarredBoards(userID int64) ([]*dto.BoardDTO, error) {
	boards, err := q.boardRepo.FindStarred(userID)
	if err != nil {
		return nil, err
	}

	items := []*dto.BoardDTO{}
	for _, b := range boards {
		items = append(items, &dto.BoardDTO{
			ID: b.ID, UserID: b.UserID, Name: b.Name, Description: b.Description,
			Cover: b.Cover, Visibility: b.Visibility, Status: b.Status,
			StarCount: b.StarCount, IsStarred: true,
			CreatedAt: b.CreatedAt, UpdatedAt: b.UpdatedAt,
		})
	}
	return items, nil
}

func (q *BoardQuery) GetBoardStats(boardID int64) (*dto.BoardStatsDTO, error) {
	stats, err := q.boardRepo.GetBoardStats(boardID)
	if err != nil {
		return nil, err
	}

	result := &dto.BoardStatsDTO{}
	if v, ok := stats["column_count"].(int); ok {
		result.ColumnCount = v
	}
	if v, ok := stats["card_count"].(int); ok {
		result.CardCount = v
	}
	if v, ok := stats["member_count"].(int); ok {
		result.MemberCount = v
	}
	if v, ok := stats["status_counts"].(map[string]int); ok {
		result.StatusCounts = v
	}
	return result, nil
}

func (q *BoardQuery) SearchBoards(keyword string, userID int64, page, pageSize int) (*dto.PaginatedResponse, error) {
	boards, total, err := q.boardRepo.Search(keyword, userID, page, pageSize)
	if err != nil {
		return nil, err
	}

	items := []*dto.BoardDTO{}
	for _, b := range boards {
		items = append(items, &dto.BoardDTO{
			ID: b.ID, UserID: b.UserID, Name: b.Name, Description: b.Description,
			Cover: b.Cover, Visibility: b.Visibility, Status: b.Status,
			StarCount: b.StarCount, CreatedAt: b.CreatedAt, UpdatedAt: b.UpdatedAt,
		})
	}

	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))
	return &dto.PaginatedResponse{
		Data: items, Total: total, Page: page, PageSize: pageSize, TotalPages: totalPages,
	}, nil
}

func (q *BoardQuery) GetCardDetail(cardID int64) (*dto.CardDTO, error) {
	card, err := q.cardRepo.FindByID(cardID)
	if err != nil {
		return nil, err
	}
	if card == nil {
		return nil, nil
	}

	cardDTO := q.cardToDTO(card)

	labels, _ := q.cardRepo.GetCardLabels(cardID)
	for _, l := range labels {
		cardDTO.Labels = append(cardDTO.Labels, &dto.LabelDTO{
			ID: l.ID, BoardID: l.BoardID, Name: l.Name, Color: l.Color, CreatedAt: l.CreatedAt,
		})
	}

	comments, _, _ := q.commentRepo.FindByCardID(cardID, 1, 100)
	for _, c := range comments {
		cardDTO.Comments = append(cardDTO.Comments, &dto.CommentDTO{
			ID: c.ID, CardID: c.CardID, UserID: c.UserID, Content: c.Content,
			CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt,
			Username: c.Username, Nickname: c.Nickname, Avatar: c.Avatar,
		})
	}

	return cardDTO, nil
}

func (q *BoardQuery) ListCardsByBoard(boardID int64, page, pageSize int) (*dto.PaginatedResponse, error) {
	cards, total, err := q.cardRepo.FindByBoardID(boardID, page, pageSize)
	if err != nil {
		return nil, err
	}

	items := []*dto.CardDTO{}
	for _, card := range cards {
		items = append(items, q.cardToDTO(card))
	}

	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))
	return &dto.PaginatedResponse{
		Data: items, Total: total, Page: page, PageSize: pageSize, TotalPages: totalPages,
	}, nil
}

func (q *BoardQuery) ListCardsByAssignee(userID int64, page, pageSize int) (*dto.PaginatedResponse, error) {
	cards, total, err := q.cardRepo.FindByAssignee(userID, page, pageSize)
	if err != nil {
		return nil, err
	}

	items := []*dto.CardDTO{}
	for _, card := range cards {
		items = append(items, q.cardToDTO(card))
	}

	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))
	return &dto.PaginatedResponse{
		Data: items, Total: total, Page: page, PageSize: pageSize, TotalPages: totalPages,
	}, nil
}

func (q *BoardQuery) GetOverdueCards(boardID int64) ([]*dto.CardDTO, error) {
	cards, err := q.cardRepo.FindOverdueCards(boardID)
	if err != nil {
		return nil, err
	}

	items := []*dto.CardDTO{}
	for _, card := range cards {
		items = append(items, q.cardToDTO(card))
	}
	return items, nil
}

func (q *BoardQuery) cardToDTO(card *cardEntity.Card) *dto.CardDTO {
	return &dto.CardDTO{
		ID: card.ID, BoardID: card.BoardID, ColumnID: card.ColumnID,
		Title: card.Title, Description: card.Description,
		AssigneeID: card.AssigneeID, CreatorID: card.CreatorID,
		Priority: card.Priority, Position: card.Position,
		DueDate: card.DueDate, StartDate: card.StartDate,
		EstimatedHours: card.EstimatedHours, SpentHours: card.SpentHours,
		CardType: card.CardType, Status: card.Status,
		CompletedAt: card.CompletedAt, IsOverdue: card.IsOverdue(),
		CreatedAt: card.CreatedAt, UpdatedAt: card.UpdatedAt,
	}
}
