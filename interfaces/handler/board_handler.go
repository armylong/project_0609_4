package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"project-board_zzl/application/command"
	"project-board_zzl/application/dto"
	"project-board_zzl/application/query"
)

type BoardHandler struct {
	boardCmd   *command.BoardCommand
	boardQuery *query.BoardQuery
}

func NewBoardHandler(boardCmd *command.BoardCommand, boardQuery *query.BoardQuery) *BoardHandler {
	return &BoardHandler{boardCmd: boardCmd, boardQuery: boardQuery}
}

func (h *BoardHandler) CreateBoard(c *gin.Context) {
	userID := c.GetInt64("user_id")
	var req dto.CreateBoardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	board, err := h.boardCmd.CreateBoard(userID, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": board})
}

func (h *BoardHandler) GetBoard(c *gin.Context) {
	userID := c.GetInt64("user_id")
	boardID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	board, err := h.boardQuery.GetBoard(boardID, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if board == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "看板不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": board})
}

func (h *BoardHandler) UpdateBoard(c *gin.Context) {
	userID := c.GetInt64("user_id")
	boardID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var req dto.UpdateBoardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	board, err := h.boardCmd.UpdateBoard(boardID, userID, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": board})
}

func (h *BoardHandler) DeleteBoard(c *gin.Context) {
	userID := c.GetInt64("user_id")
	boardID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.boardCmd.DeleteBoard(boardID, userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

func (h *BoardHandler) ListBoards(c *gin.Context) {
	userID := c.GetInt64("user_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	result, err := h.boardQuery.ListBoards(userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *BoardHandler) GetStarredBoards(c *gin.Context) {
	userID := c.GetInt64("user_id")
	boards, err := h.boardQuery.GetStarredBoards(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": boards})
}

func (h *BoardHandler) ToggleStar(c *gin.Context) {
	userID := c.GetInt64("user_id")
	boardID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	starred, err := h.boardCmd.ToggleStar(userID, boardID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"starred": starred})
}

func (h *BoardHandler) GetBoardStats(c *gin.Context) {
	boardID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	stats, err := h.boardQuery.GetBoardStats(boardID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": stats})
}

func (h *BoardHandler) SearchBoards(c *gin.Context) {
	userID := c.GetInt64("user_id")
	keyword := c.Query("keyword")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	result, err := h.boardQuery.SearchBoards(keyword, userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}
