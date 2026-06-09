package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"project-board_zzl/domain/search/entity"
	searchRepo "project-board_zzl/domain/search/repository"
)

type SearchHandler struct {
	searchRepo *searchRepo.SearchRepository
}

func NewSearchHandler(searchRepo *searchRepo.SearchRepository) *SearchHandler {
	return &SearchHandler{searchRepo: searchRepo}
}

func (h *SearchHandler) Search(c *gin.Context) {
	filter := &entity.SearchFilter{
		Keyword:  c.Query("keyword"),
		SortBy:   c.DefaultQuery("sort_by", "created_at"),
		SortOrder: c.DefaultQuery("sort_order", "desc"),
	}

	if boardID, err := strconv.ParseInt(c.Query("board_id"), 10, 64); err == nil {
		filter.BoardID = boardID
	}
	if page, err := strconv.Atoi(c.Query("page")); err == nil {
		filter.Page = page
	} else {
		filter.Page = 1
	}
	if pageSize, err := strconv.Atoi(c.Query("page_size")); err == nil {
		filter.PageSize = pageSize
	} else {
		filter.PageSize = 20
	}

	if types := c.QueryArray("type"); len(types) > 0 {
		filter.Types = types
	}

	result, err := h.searchRepo.Search(filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": result})
}

func (h *SearchHandler) SearchCards(c *gin.Context) {
	filter := &entity.SearchFilter{
		Keyword:   c.Query("keyword"),
		Status:    c.Query("status"),
		SortBy:    c.DefaultQuery("sort_by", "created_at"),
		SortOrder: c.DefaultQuery("sort_order", "desc"),
	}

	if boardID, err := strconv.ParseInt(c.Query("board_id"), 10, 64); err == nil {
		filter.BoardID = boardID
	}
	if assigneeID, err := strconv.ParseInt(c.Query("assignee_id"), 10, 64); err == nil {
		filter.AssigneeID = assigneeID
	}
	if priority, err := strconv.Atoi(c.Query("priority")); err == nil {
		filter.Priority = priority
	}
	if page, err := strconv.Atoi(c.Query("page")); err == nil {
		filter.Page = page
	} else {
		filter.Page = 1
	}
	if pageSize, err := strconv.Atoi(c.Query("page_size")); err == nil {
		filter.PageSize = pageSize
	} else {
		filter.PageSize = 20
	}

	filter.DueBefore = c.Query("due_before")
	filter.DueAfter = c.Query("due_after")

	if labelIDs := c.QueryArray("label_id"); len(labelIDs) > 0 {
		for _, idStr := range labelIDs {
			if id, err := strconv.ParseInt(idStr, 10, 64); err == nil {
				filter.LabelIDs = append(filter.LabelIDs, id)
			}
		}
	}

	result, err := h.searchRepo.SearchCards(filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": result})
}

func (h *SearchHandler) RebuildIndex(c *gin.Context) {
	boardID, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	if err := h.searchRepo.RebuildIndex(boardID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "索引重建完成"})
}

func (h *SearchHandler) GetPopularKeywords(c *gin.Context) {
	boardID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	keywords, err := h.searchRepo.GetPopularKeywords(boardID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": keywords})
}
