package service

import (
	"errors"

	"project-board_zzl/domain/sprint/entity"
	"project-board_zzl/domain/sprint/repository"
)

type SprintDomainService struct {
	sprintRepo *repository.SprintRepository
}

func NewSprintDomainService(sprintRepo *repository.SprintRepository) *SprintDomainService {
	return &SprintDomainService{sprintRepo: sprintRepo}
}

func (s *SprintDomainService) StartSprint(sprintID int64) error {
	sprint, err := s.sprintRepo.FindByID(sprintID)
	if err != nil {
		return err
	}
	if sprint == nil {
		return errors.New("迭代不存在")
	}
	if !sprint.CanStart() {
		return errors.New("当前迭代状态不允许启动")
	}

	active, _ := s.sprintRepo.FindActiveByBoardID(sprint.BoardID)
	if active != nil {
		return errors.New("该看板已有进行中的迭代")
	}

	sprint.Start()
	return s.sprintRepo.Update(sprint)
}

func (s *SprintDomainService) CompleteSprint(sprintID int64) error {
	sprint, err := s.sprintRepo.FindByID(sprintID)
	if err != nil {
		return err
	}
	if sprint == nil {
		return errors.New("迭代不存在")
	}
	if !sprint.CanComplete() {
		return errors.New("当前迭代状态不允许完成")
	}

	sprint.Complete()
	return s.sprintRepo.Update(sprint)
}

func (s *SprintDomainService) AddCardToSprint(sprintID, cardID int64) error {
	sprint, err := s.sprintRepo.FindByID(sprintID)
	if err != nil {
		return err
	}
	if sprint == nil {
		return errors.New("迭代不存在")
	}
	if sprint.Status == "completed" {
		return errors.New("已完成的迭代不能添加卡片")
	}
	return s.sprintRepo.AddCard(sprintID, cardID)
}

func (s *SprintDomainService) GetSprintWithCards(sprintID int64) (*entity.Sprint, error) {
	sprint, err := s.sprintRepo.FindByID(sprintID)
	if err != nil {
		return nil, err
	}
	if sprint == nil {
		return nil, errors.New("迭代不存在")
	}
	return sprint, nil
}
