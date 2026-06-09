package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	exportEntity "project-board_zzl/domain/export/entity"
	exportRepo "project-board_zzl/domain/export/repository"
	exportService "project-board_zzl/domain/export/service"
)

type ExportHandler struct {
	exportRepo *exportRepo.ExportRepository
	exportSvc  *exportService.ExportDomainService
}

func NewExportHandler(exportRepo *exportRepo.ExportRepository, exportSvc *exportService.ExportDomainService) *ExportHandler {
	return &ExportHandler{exportRepo: exportRepo, exportSvc: exportSvc}
}

func (h *ExportHandler) CreateExport(c *gin.Context) {
	boardID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	userID := c.GetInt64("userID")

	var req struct {
		Format            string `json:"format"`
		IncludeCards      *bool  `json:"include_cards"`
		IncludeComments   *bool  `json:"include_comments"`
		IncludeActivities *bool  `json:"include_activities"`
		IncludeMembers    *bool  `json:"include_members"`
		IncludeLabels     *bool  `json:"include_labels"`
		IncludeSprints    *bool  `json:"include_sprints"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	config := exportEntity.DefaultExportConfig()
	if req.Format != "" {
		config.Format = req.Format
	}
	if req.IncludeCards != nil {
		config.IncludeCards = *req.IncludeCards
	}
	if req.IncludeComments != nil {
		config.IncludeComments = *req.IncludeComments
	}
	if req.IncludeActivities != nil {
		config.IncludeActivities = *req.IncludeActivities
	}
	if req.IncludeMembers != nil {
		config.IncludeMembers = *req.IncludeMembers
	}
	if req.IncludeLabels != nil {
		config.IncludeLabels = *req.IncludeLabels
	}
	if req.IncludeSprints != nil {
		config.IncludeSprints = *req.IncludeSprints
	}

	task, err := h.exportSvc.CreateExportTask(boardID, userID, config)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": task})
}

func (h *ExportHandler) GetExport(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	task, err := h.exportSvc.GetExportTask(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if task == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "导出任务不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": task})
}

func (h *ExportHandler) ListExports(c *gin.Context) {
	userID := c.GetInt64("userID")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	tasks, total, err := h.exportSvc.ListUserExports(userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": tasks,
		"total": total,
		"page": page,
		"page_size": pageSize,
	})
}

func (h *ExportHandler) DeleteExport(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	if err := h.exportSvc.DeleteExport(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "已删除"})
}

func (h *ExportHandler) DownloadExport(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)

	task, err := h.exportSvc.GetExportTask(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if task == nil || !task.IsCompleted() {
		c.JSON(http.StatusNotFound, gin.H{"error": "导出文件不存在"})
		return
	}

	c.File(task.FilePath)
}
