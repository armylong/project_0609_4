package service

import (
	"errors"

	"project-board_zzl/domain/board/entity"
	boardRepo "project-board_zzl/domain/board/repository"
	memberRepo "project-board_zzl/domain/member/repository"
)

type BoardDomainService struct {
	boardRepo  *boardRepo.BoardRepository
	memberRepo *memberRepo.MemberRepository
}

func NewBoardDomainService(boardRepo *boardRepo.BoardRepository, memberRepo *memberRepo.MemberRepository) *BoardDomainService {
	return &BoardDomainService{boardRepo: boardRepo, memberRepo: memberRepo}
}

func (s *BoardDomainService) CanAccessBoard(boardID, userID int64) (bool, string, error) {
	board, err := s.boardRepo.FindByID(boardID)
	if err != nil {
		return false, "", err
	}
	if board == nil {
		return false, "", errors.New("看板不存在")
	}
	if board.Visibility == "public" {
		return true, "viewer", nil
	}
	if board.IsOwner(userID) {
		return true, "owner", nil
	}
	member, err := s.memberRepo.FindByBoardAndUser(boardID, userID)
	if err != nil {
		return false, "", err
	}
	if member != nil {
		return true, member.Role, nil
	}
	return false, "", errors.New("无权访问此看板")
}

func (s *BoardDomainService) ValidateBoardCreation(name string) error {
	if name == "" {
		return errors.New("看板名称不能为空")
	}
	if len(name) > 128 {
		return errors.New("看板名称不能超过128个字符")
	}
	return nil
}

func (s *BoardDomainService) GetBoardWithDetails(boardID, userID int64) (*entity.Board, error) {
	board, err := s.boardRepo.FindByID(boardID)
	if err != nil {
		return nil, err
	}
	if board == nil {
		return nil, errors.New("看板不存在")
	}

	board.IsStarred = s.boardRepo.IsStarred(userID, boardID)

	return board, nil
}
