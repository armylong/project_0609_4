package command

import (
	"errors"

	"project-board_zzl/application/dto"
	activityEntity "project-board_zzl/domain/activity/entity"
	activityRepo "project-board_zzl/domain/activity/repository"
	boardEntity "project-board_zzl/domain/board/entity"
	boardRepo "project-board_zzl/domain/board/repository"
	"project-board_zzl/domain/board/service"
	memberEntity "project-board_zzl/domain/member/entity"
	memberRepo "project-board_zzl/domain/member/repository"
)

type BoardCommand struct {
	boardRepo    *boardRepo.BoardRepository
	memberRepo   *memberRepo.MemberRepository
	activityRepo *activityRepo.ActivityRepository
	boardSvc     *service.BoardDomainService
}

func NewBoardCommand(boardRepo *boardRepo.BoardRepository, memberRepo *memberRepo.MemberRepository, activityRepo *activityRepo.ActivityRepository, boardSvc *service.BoardDomainService) *BoardCommand {
	return &BoardCommand{boardRepo: boardRepo, memberRepo: memberRepo, activityRepo: activityRepo, boardSvc: boardSvc}
}

func (c *BoardCommand) CreateBoard(userID int64, req *dto.CreateBoardRequest) (*dto.BoardDTO, error) {
	if err := c.boardSvc.ValidateBoardCreation(req.Name); err != nil {
		return nil, err
	}

	board := boardEntity.NewBoard(userID, req.Name, req.Description)
	if req.Visibility != "" {
		board.Visibility = req.Visibility
	}
	if req.Cover != "" {
		board.Cover = req.Cover
	}

	id, err := c.boardRepo.Save(board)
	if err != nil {
		return nil, err
	}

	c.memberRepo.Save(&memberEntity.Member{
		BoardID: id,
		UserID:  userID,
		Role:    "owner",
	})

	c.logActivity(id, userID, "create_board", "board", id, "创建了看板")

	board.ID = id
	return c.toDTO(board, userID), nil
}

func (c *BoardCommand) UpdateBoard(boardID, userID int64, req *dto.UpdateBoardRequest) (*dto.BoardDTO, error) {
	board, err := c.boardRepo.FindByID(boardID)
	if err != nil {
		return nil, err
	}
	if board == nil {
		return nil, errors.New("看板不存在")
	}

	if req.Name != "" {
		board.Name = req.Name
	}
	if req.Description != "" {
		board.Description = req.Description
	}
	if req.Cover != "" {
		board.Cover = req.Cover
	}
	if req.Visibility != "" {
		board.Visibility = req.Visibility
	}
	if req.Status != nil {
		board.Status = *req.Status
	}
	if req.Position != nil {
		board.Position = *req.Position
	}

	if err := c.boardRepo.Update(board); err != nil {
		return nil, err
	}

	c.logActivity(boardID, userID, "update_board", "board", boardID, "更新了看板信息")
	return c.toDTO(board, userID), nil
}

func (c *BoardCommand) DeleteBoard(boardID, userID int64) error {
	board, err := c.boardRepo.FindByID(boardID)
	if err != nil {
		return err
	}
	if board == nil {
		return errors.New("看板不存在")
	}
	if !board.IsOwner(userID) {
		return errors.New("只有看板所有者才能删除看板")
	}

	c.logActivity(boardID, userID, "delete_board", "board", boardID, "删除了看板")
	return c.boardRepo.Delete(boardID)
}

func (c *BoardCommand) ToggleStar(userID, boardID int64) (bool, error) {
	starred, err := c.boardRepo.ToggleStar(userID, boardID)
	if err != nil {
		return false, err
	}
	action := "star_board"
	if !starred {
		action = "unstar_board"
	}
	c.logActivity(boardID, userID, action, "board", boardID, "")
	return starred, nil
}

func (c *BoardCommand) logActivity(boardID, userID int64, action, targetType string, targetID int64, detail string) {
	c.activityRepo.Save(&activityEntity.Activity{
		BoardID:    boardID,
		UserID:     userID,
		Action:     action,
		TargetType: targetType,
		TargetID:   targetID,
		Detail:     detail,
	})
}

func (c *BoardCommand) toDTO(board *boardEntity.Board, userID int64) *dto.BoardDTO {
	return &dto.BoardDTO{
		ID:          board.ID,
		UserID:      board.UserID,
		Name:        board.Name,
		Description: board.Description,
		Cover:       board.Cover,
		Visibility:  board.Visibility,
		Status:      board.Status,
		Position:    board.Position,
		StarCount:   board.StarCount,
		IsStarred:   c.boardRepo.IsStarred(userID, board.ID),
		CreatedAt:   board.CreatedAt,
		UpdatedAt:   board.UpdatedAt,
	}
}
