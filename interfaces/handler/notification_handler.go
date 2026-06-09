package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"project-board_zzl/domain/notification/repository"
	"project-board_zzl/domain/notification/service"
)

type NotificationHandler struct {
	notificationRepo *repository.NotificationRepository
	notificationSvc  *service.NotificationDomainService
}

func NewNotificationHandler(notificationRepo *repository.NotificationRepository, notificationSvc *service.NotificationDomainService) *NotificationHandler {
	return &NotificationHandler{notificationRepo: notificationRepo, notificationSvc: notificationSvc}
}

func (h *NotificationHandler) ListNotifications(c *gin.Context) {
	userID := c.GetInt64("userID")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	notifications, total, err := h.notificationRepo.FindByUserID(userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  notifications,
		"total": total,
		"page":  page,
		"page_size": pageSize,
	})
}

func (h *NotificationHandler) ListUnreadNotifications(c *gin.Context) {
	userID := c.GetInt64("userID")

	notifications, err := h.notificationRepo.FindUnreadByUserID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": notifications})
}

func (h *NotificationHandler) GetUnreadCount(c *gin.Context) {
	userID := c.GetInt64("userID")

	count, err := h.notificationSvc.GetUnreadCount(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"count": count})
}

func (h *NotificationHandler) MarkAsRead(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	if err := h.notificationRepo.MarkAsRead(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "已标记为已读"})
}

func (h *NotificationHandler) MarkAllAsRead(c *gin.Context) {
	userID := c.GetInt64("userID")

	if err := h.notificationSvc.MarkAllRead(userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "已全部标记为已读"})
}

func (h *NotificationHandler) DeleteNotification(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	if err := h.notificationRepo.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "已删除"})
}

func (h *NotificationHandler) GetPreference(c *gin.Context) {
	userID := c.GetInt64("userID")

	pref, err := h.notificationRepo.FindPreferenceByUserID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": pref})
}

func (h *NotificationHandler) UpdatePreference(c *gin.Context) {
	userID := c.GetInt64("userID")

	pref, err := h.notificationRepo.FindPreferenceByUserID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var req struct {
		CardAssigned       *bool `json:"card_assigned"`
		CardDueSoon        *bool `json:"card_due_soon"`
		CardCommented      *bool `json:"card_commented"`
		CardMoved          *bool `json:"card_moved"`
		BoardMemberAdded   *bool `json:"board_member_added"`
		BoardMemberRemoved *bool `json:"board_member_removed"`
		SprintStarted      *bool `json:"sprint_started"`
		SprintCompleted    *bool `json:"sprint_completed"`
		DailyDigest        *bool `json:"daily_digest"`
		WeeklyDigest       *bool `json:"weekly_digest"`
		EmailNotification  *bool `json:"email_notification"`
		InAppNotification  *bool `json:"in_app_notification"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.CardAssigned != nil {
		pref.CardAssigned = *req.CardAssigned
	}
	if req.CardDueSoon != nil {
		pref.CardDueSoon = *req.CardDueSoon
	}
	if req.CardCommented != nil {
		pref.CardCommented = *req.CardCommented
	}
	if req.CardMoved != nil {
		pref.CardMoved = *req.CardMoved
	}
	if req.BoardMemberAdded != nil {
		pref.BoardMemberAdded = *req.BoardMemberAdded
	}
	if req.BoardMemberRemoved != nil {
		pref.BoardMemberRemoved = *req.BoardMemberRemoved
	}
	if req.SprintStarted != nil {
		pref.SprintStarted = *req.SprintStarted
	}
	if req.SprintCompleted != nil {
		pref.SprintCompleted = *req.SprintCompleted
	}
	if req.DailyDigest != nil {
		pref.DailyDigest = *req.DailyDigest
	}
	if req.WeeklyDigest != nil {
		pref.WeeklyDigest = *req.WeeklyDigest
	}
	if req.EmailNotification != nil {
		pref.EmailNotification = *req.EmailNotification
	}
	if req.InAppNotification != nil {
		pref.InAppNotification = *req.InAppNotification
	}

	if err := h.notificationRepo.SavePreference(pref); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": pref})
}
