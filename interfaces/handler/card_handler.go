package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"project-board_zzl/application/command"
	"project-board_zzl/application/dto"
	"project-board_zzl/application/query"
)

type CardHandler struct {
	cardCmd   *command.CardCommand
	boardQuery *query.BoardQuery
}

func NewCardHandler(cardCmd *command.CardCommand, boardQuery *query.BoardQuery) *CardHandler {
	return &CardHandler{cardCmd: cardCmd, boardQuery: boardQuery}
}

func (h *CardHandler) CreateCard(c *gin.Context) {
	userID := c.GetInt64("user_id")
	var req dto.CreateCardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	id, err := h.cardCmd.CreateCard(userID, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": gin.H{"id": id}})
}

func (h *CardHandler) GetCard(c *gin.Context) {
	cardID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	card, err := h.boardQuery.GetCardDetail(cardID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if card == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "卡片不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": card})
}

func (h *CardHandler) UpdateCard(c *gin.Context) {
	userID := c.GetInt64("user_id")
	cardID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var req dto.UpdateCardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.cardCmd.UpdateCard(cardID, userID, &req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "更新成功"})
}

func (h *CardHandler) MoveCard(c *gin.Context) {
	userID := c.GetInt64("user_id")
	cardID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var req dto.MoveCardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.cardCmd.MoveCard(cardID, userID, &req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "移动成功"})
}

func (h *CardHandler) DeleteCard(c *gin.Context) {
	userID := c.GetInt64("user_id")
	cardID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.cardCmd.DeleteCard(cardID, userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

func (h *CardHandler) CompleteCard(c *gin.Context) {
	userID := c.GetInt64("user_id")
	cardID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.cardCmd.CompleteCard(cardID, userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "卡片已完成"})
}

func (h *CardHandler) ReopenCard(c *gin.Context) {
	userID := c.GetInt64("user_id")
	cardID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.cardCmd.ReopenCard(cardID, userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "卡片已重新打开"})
}

func (h *CardHandler) AddLabel(c *gin.Context) {
	userID := c.GetInt64("user_id")
	cardID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	labelID, _ := strconv.ParseInt(c.Param("label_id"), 10, 64)
	if err := h.cardCmd.AddLabel(cardID, labelID, userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "标签添加成功"})
}

func (h *CardHandler) RemoveLabel(c *gin.Context) {
	userID := c.GetInt64("user_id")
	cardID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	labelID, _ := strconv.ParseInt(c.Param("label_id"), 10, 64)
	if err := h.cardCmd.RemoveLabel(cardID, labelID, userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "标签移除成功"})
}

func (h *CardHandler) AddAssignee(c *gin.Context) {
	userID := c.GetInt64("user_id")
	cardID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var req struct {
		UserID int64 `json:"user_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.cardCmd.AddAssignee(cardID, req.UserID, userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "指派成功"})
}

func (h *CardHandler) RemoveAssignee(c *gin.Context) {
	userID := c.GetInt64("user_id")
	cardID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	assigneeID, _ := strconv.ParseInt(c.Param("user_id"), 10, 64)
	if err := h.cardCmd.RemoveAssignee(cardID, assigneeID, userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "取消指派成功"})
}

func (h *CardHandler) ListCardsByBoard(c *gin.Context) {
	boardID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	result, err := h.boardQuery.ListCardsByBoard(boardID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *CardHandler) ListMyCards(c *gin.Context) {
	userID := c.GetInt64("user_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	result, err := h.boardQuery.ListCardsByAssignee(userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *CardHandler) GetOverdueCards(c *gin.Context) {
	boardID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	cards, err := h.boardQuery.GetOverdueCards(boardID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": cards})
}
