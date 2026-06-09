package command

import (
	"errors"

	"project-board_zzl/application/dto"
	activityEntity "project-board_zzl/domain/activity/entity"
	activityRepo "project-board_zzl/domain/activity/repository"
	cardEntity "project-board_zzl/domain/card/entity"
	cardRepo "project-board_zzl/domain/card/repository"
	"project-board_zzl/domain/card/service"
	columnRepo "project-board_zzl/domain/column/repository"
)

type CardCommand struct {
	cardRepo     *cardRepo.CardRepository
	columnRepo   *columnRepo.ColumnRepository
	activityRepo *activityRepo.ActivityRepository
	cardSvc      *service.CardDomainService
}

func NewCardCommand(cardRepo *cardRepo.CardRepository, columnRepo *columnRepo.ColumnRepository, activityRepo *activityRepo.ActivityRepository, cardSvc *service.CardDomainService) *CardCommand {
	return &CardCommand{cardRepo: cardRepo, columnRepo: columnRepo, activityRepo: activityRepo, cardSvc: cardSvc}
}

func (c *CardCommand) getBoardIDByColumnID(columnID int64) (int64, error) {
	col, err := c.columnRepo.FindByID(columnID)
	if err != nil {
		return 0, err
	}
	if col == nil {
		return 0, errors.New("列不存在")
	}
	return col.BoardID, nil
}

func (c *CardCommand) CreateCard(userID int64, req *dto.CreateCardRequest) (int64, error) {
	if err := c.cardSvc.ValidateCardCreation(req.Title, req.ColumnID); err != nil {
		return 0, err
	}

	boardID, err := c.getBoardIDByColumnID(req.ColumnID)
	if err != nil {
		return 0, err
	}

	priority := 0
	if req.Priority != nil {
		priority = *req.Priority
	}
	estimatedHours := 0.0
	if req.EstimatedHours != nil {
		estimatedHours = *req.EstimatedHours
	}
	cardType := "task"
	if req.CardType != "" {
		cardType = req.CardType
	}

	card := &cardEntity.Card{
		BoardID:        boardID,
		ColumnID:       req.ColumnID,
		Title:          req.Title,
		Description:    req.Description,
		AssigneeID:     req.AssigneeID,
		CreatorID:      userID,
		Priority:       priority,
		DueDate:        req.DueDate,
		StartDate:      req.StartDate,
		EstimatedHours: estimatedHours,
		CardType:       cardType,
		Status:         "open",
	}

	id, err := c.cardRepo.Save(card)
	if err != nil {
		return 0, err
	}

	c.logActivity(boardID, userID, "create_card", "card", id, "创建了卡片: "+req.Title)
	return id, nil
}

func (c *CardCommand) UpdateCard(cardID, userID int64, req *dto.UpdateCardRequest) error {
	card, err := c.cardRepo.FindByID(cardID)
	if err != nil {
		return err
	}
	if card == nil {
		return errors.New("卡片不存在")
	}

	if req.Title != "" {
		card.Title = req.Title
	}
	if req.Description != "" {
		card.Description = req.Description
	}
	if req.AssigneeID != nil {
		card.AssigneeID = *req.AssigneeID
	}
	if req.Priority != nil {
		card.Priority = *req.Priority
	}
	if req.DueDate != nil {
		card.DueDate = req.DueDate
	}
	if req.StartDate != nil {
		card.StartDate = req.StartDate
	}
	if req.EstimatedHours != nil {
		card.EstimatedHours = *req.EstimatedHours
	}
	if req.SpentHours != nil {
		card.SpentHours = *req.SpentHours
	}
	if req.CardType != "" {
		card.CardType = req.CardType
	}

	c.logActivity(card.BoardID, userID, "update_card", "card", cardID, "更新了卡片: "+card.Title)
	return c.cardRepo.Update(card)
}

func (c *CardCommand) MoveCard(cardID, userID int64, req *dto.MoveCardRequest) error {
	card, err := c.cardRepo.FindByID(cardID)
	if err != nil {
		return err
	}
	if card == nil {
		return errors.New("卡片不存在")
	}

	c.logActivity(card.BoardID, userID, "move_card", "card", cardID, "移动了卡片: "+card.Title)
	return c.cardSvc.MoveCard(cardID, req.ColumnID, int64(req.Position))
}

func (c *CardCommand) DeleteCard(cardID, userID int64) error {
	card, err := c.cardRepo.FindByID(cardID)
	if err != nil {
		return err
	}
	if card == nil {
		return errors.New("卡片不存在")
	}

	c.logActivity(card.BoardID, userID, "delete_card", "card", cardID, "删除了卡片: "+card.Title)
	return c.cardRepo.Delete(cardID)
}

func (c *CardCommand) CompleteCard(cardID, userID int64) error {
	card, err := c.cardRepo.FindByID(cardID)
	if err != nil {
		return err
	}
	if card == nil {
		return errors.New("卡片不存在")
	}

	c.logActivity(card.BoardID, userID, "complete_card", "card", cardID, "完成了卡片: "+card.Title)
	return c.cardSvc.CompleteCard(cardID)
}

func (c *CardCommand) ReopenCard(cardID, userID int64) error {
	card, err := c.cardRepo.FindByID(cardID)
	if err != nil {
		return err
	}
	if card == nil {
		return errors.New("卡片不存在")
	}

	c.logActivity(card.BoardID, userID, "reopen_card", "card", cardID, "重新打开了卡片: "+card.Title)
	return c.cardSvc.ReopenCard(cardID)
}

func (c *CardCommand) AddLabel(cardID, labelID, userID int64) error {
	card, err := c.cardRepo.FindByID(cardID)
	if err != nil {
		return err
	}
	if card == nil {
		return errors.New("卡片不存在")
	}
	c.logActivity(card.BoardID, userID, "add_label", "card", cardID, "")
	return c.cardRepo.AddLabel(cardID, labelID)
}

func (c *CardCommand) RemoveLabel(cardID, labelID, userID int64) error {
	return c.cardRepo.RemoveLabel(cardID, labelID)
}

func (c *CardCommand) AddAssignee(cardID, assigneeID, userID int64) error {
	card, err := c.cardRepo.FindByID(cardID)
	if err != nil {
		return err
	}
	if card == nil {
		return errors.New("卡片不存在")
	}
	c.logActivity(card.BoardID, userID, "add_assignee", "card", cardID, "")
	return c.cardRepo.AddAssignee(cardID, assigneeID)
}

func (c *CardCommand) RemoveAssignee(cardID, assigneeID, userID int64) error {
	return c.cardRepo.RemoveAssignee(cardID, assigneeID)
}

func (c *CardCommand) logActivity(boardID, userID int64, action, targetType string, targetID int64, detail string) {
	c.activityRepo.Save(&activityEntity.Activity{
		BoardID:    boardID,
		UserID:     userID,
		Action:     action,
		TargetType: targetType,
		TargetID:   targetID,
		Detail:     detail,
	})
}
