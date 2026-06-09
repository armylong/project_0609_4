package service

import (
	"errors"

	"project-board_zzl/domain/card/entity"
	"project-board_zzl/domain/card/repository"
	columnRepo "project-board_zzl/domain/column/repository"
)

type CardDomainService struct {
	cardRepo   *repository.CardRepository
	columnRepo *columnRepo.ColumnRepository
}

func NewCardDomainService(cardRepo *repository.CardRepository, columnRepo *columnRepo.ColumnRepository) *CardDomainService {
	return &CardDomainService{cardRepo: cardRepo, columnRepo: columnRepo}
}

func (s *CardDomainService) ValidateCardCreation(title string, columnID int64) error {
	if title == "" {
		return errors.New("卡片标题不能为空")
	}
	if len(title) > 256 {
		return errors.New("卡片标题不能超过256个字符")
	}
	col, err := s.columnRepo.FindByID(columnID)
	if err != nil {
		return err
	}
	if col == nil {
		return errors.New("列不存在")
	}
	return nil
}

func (s *CardDomainService) MoveCard(cardID, targetColumnID, position int64) error {
	card, err := s.cardRepo.FindByID(cardID)
	if err != nil {
		return err
	}
	if card == nil {
		return errors.New("卡片不存在")
	}

	col, err := s.columnRepo.FindByID(targetColumnID)
	if err != nil {
		return err
	}
	if col == nil {
		return errors.New("目标列不存在")
	}

	if col.BoardID != card.BoardID {
		return errors.New("目标列不属于当前看板")
	}

	card.MoveToColumn(targetColumnID, int(position))
	return s.cardRepo.MoveCard(cardID, targetColumnID, int(position))
}

func (s *CardDomainService) CompleteCard(cardID int64) error {
	card, err := s.cardRepo.FindByID(cardID)
	if err != nil {
		return err
	}
	if card == nil {
		return errors.New("卡片不存在")
	}
	card.Complete()
	return s.cardRepo.Update(card)
}

func (s *CardDomainService) ReopenCard(cardID int64) error {
	card, err := s.cardRepo.FindByID(cardID)
	if err != nil {
		return err
	}
	if card == nil {
		return errors.New("卡片不存在")
	}
	card.Reopen()
	return s.cardRepo.Update(card)
}

func (s *CardDomainService) GetCardWithDetails(cardID int64) (*entity.Card, error) {
	card, err := s.cardRepo.FindByID(cardID)
	if err != nil {
		return nil, err
	}
	if card == nil {
		return nil, errors.New("卡片不存在")
	}

	return card, nil
}
