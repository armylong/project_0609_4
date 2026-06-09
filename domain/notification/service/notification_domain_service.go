package service

import (
	"fmt"

	"project-board_zzl/domain/notification/entity"
	"project-board_zzl/domain/notification/repository"
)

type NotificationDomainService struct {
	notificationRepo *repository.NotificationRepository
}

func NewNotificationDomainService(notificationRepo *repository.NotificationRepository) *NotificationDomainService {
	return &NotificationDomainService{notificationRepo: notificationRepo}
}

func (s *NotificationDomainService) NotifyCardAssigned(userID, boardID, cardID int64, cardTitle string) error {
	pref, err := s.notificationRepo.FindPreferenceByUserID(userID)
	if err != nil {
		return err
	}
	if !pref.CardAssigned || !pref.InAppNotification {
		return nil
	}

	n := entity.NewNotification(userID, boardID, "card_assigned", "卡片分配",
		fmt.Sprintf("你被分配了卡片: %s", cardTitle))
	n.SourceID = cardID
	n.SourceType = "card"

	_, err = s.notificationRepo.Save(n)
	return err
}

func (s *NotificationDomainService) NotifyCardDueSoon(userID, boardID, cardID int64, cardTitle string) error {
	pref, err := s.notificationRepo.FindPreferenceByUserID(userID)
	if err != nil {
		return err
	}
	if !pref.CardDueSoon || !pref.InAppNotification {
		return nil
	}

	n := entity.NewNotification(userID, boardID, "card_due_soon", "卡片即将到期",
		fmt.Sprintf("卡片即将到期: %s", cardTitle))
	n.SourceID = cardID
	n.SourceType = "card"

	_, err = s.notificationRepo.Save(n)
	return err
}

func (s *NotificationDomainService) NotifyCardCommented(userID, boardID, cardID int64, cardTitle, commenter string) error {
	pref, err := s.notificationRepo.FindPreferenceByUserID(userID)
	if err != nil {
		return err
	}
	if !pref.CardCommented || !pref.InAppNotification {
		return nil
	}

	n := entity.NewNotification(userID, boardID, "card_commented", "卡片新评论",
		fmt.Sprintf("%s 评论了卡片: %s", commenter, cardTitle))
	n.SourceID = cardID
	n.SourceType = "card"

	_, err = s.notificationRepo.Save(n)
	return err
}

func (s *NotificationDomainService) NotifyCardMoved(userID, boardID, cardID int64, cardTitle, fromColumn, toColumn string) error {
	pref, err := s.notificationRepo.FindPreferenceByUserID(userID)
	if err != nil {
		return err
	}
	if !pref.CardMoved || !pref.InAppNotification {
		return nil
	}

	n := entity.NewNotification(userID, boardID, "card_moved", "卡片移动",
		fmt.Sprintf("卡片 '%s' 从 '%s' 移动到 '%s'", cardTitle, fromColumn, toColumn))
	n.SourceID = cardID
	n.SourceType = "card"

	_, err = s.notificationRepo.Save(n)
	return err
}

func (s *NotificationDomainService) NotifyBoardMemberAdded(userID, boardID int64, boardName string) error {
	pref, err := s.notificationRepo.FindPreferenceByUserID(userID)
	if err != nil {
		return err
	}
	if !pref.BoardMemberAdded || !pref.InAppNotification {
		return nil
	}

	n := entity.NewNotification(userID, boardID, "board_member_added", "加入看板",
		fmt.Sprintf("你被添加到看板: %s", boardName))
	n.SourceID = boardID
	n.SourceType = "board"

	_, err = s.notificationRepo.Save(n)
	return err
}

func (s *NotificationDomainService) NotifySprintStarted(userID, boardID, sprintID int64, sprintName string) error {
	pref, err := s.notificationRepo.FindPreferenceByUserID(userID)
	if err != nil {
		return err
	}
	if !pref.SprintStarted || !pref.InAppNotification {
		return nil
	}

	n := entity.NewNotification(userID, boardID, "sprint_started", "Sprint开始",
		fmt.Sprintf("Sprint '%s' 已开始", sprintName))
	n.SourceID = sprintID
	n.SourceType = "sprint"

	_, err = s.notificationRepo.Save(n)
	return err
}

func (s *NotificationDomainService) NotifySprintCompleted(userID, boardID, sprintID int64, sprintName string) error {
	pref, err := s.notificationRepo.FindPreferenceByUserID(userID)
	if err != nil {
		return err
	}
	if !pref.SprintCompleted || !pref.InAppNotification {
		return nil
	}

	n := entity.NewNotification(userID, boardID, "sprint_completed", "Sprint完成",
		fmt.Sprintf("Sprint '%s' 已完成", sprintName))
	n.SourceID = sprintID
	n.SourceType = "sprint"

	_, err = s.notificationRepo.Save(n)
	return err
}

func (s *NotificationDomainService) GetUnreadCount(userID int64) (int64, error) {
	return s.notificationRepo.GetUnreadCount(userID)
}

func (s *NotificationDomainService) MarkAllRead(userID int64) error {
	return s.notificationRepo.MarkAllAsRead(userID)
}

func (s *NotificationDomainService) CleanupOldNotifications(days int) (int64, error) {
	return s.notificationRepo.CleanupOldNotifications(days)
}
