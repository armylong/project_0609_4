package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"project-board_zzl/application/dto"
	activityRepo "project-board_zzl/domain/activity/repository"
	attachmentRepo "project-board_zzl/domain/attachment/repository"
	checklistEntity "project-board_zzl/domain/checklist/entity"
	checklistRepo "project-board_zzl/domain/checklist/repository"
	commentEntity "project-board_zzl/domain/comment/entity"
	commentRepo "project-board_zzl/domain/comment/repository"
	labelEntity "project-board_zzl/domain/label/entity"
	labelRepo "project-board_zzl/domain/label/repository"
	memberEntity "project-board_zzl/domain/member/entity"
	memberRepo "project-board_zzl/domain/member/repository"
	sprintEntity "project-board_zzl/domain/sprint/entity"
	sprintRepo "project-board_zzl/domain/sprint/repository"
)

type LabelHandler struct {
	labelRepo    *labelRepo.LabelRepository
	activityRepo *activityRepo.ActivityRepository
}

type MemberHandler struct {
	memberRepo   *memberRepo.MemberRepository
	activityRepo *activityRepo.ActivityRepository
}

type CommentHandler struct {
	commentRepo  *commentRepo.CommentRepository
	activityRepo *activityRepo.ActivityRepository
}

type AttachmentHandler struct {
	attachmentRepo *attachmentRepo.AttachmentRepository
	activityRepo   *activityRepo.ActivityRepository
}

type ChecklistHandler struct {
	checklistRepo *checklistRepo.ChecklistRepository
	activityRepo  *activityRepo.ActivityRepository
}

type SprintHandler struct {
	sprintRepo   *sprintRepo.SprintRepository
	activityRepo *activityRepo.ActivityRepository
}

type ActivityHandler struct {
	activityRepo *activityRepo.ActivityRepository
}

func NewLabelHandler(labelRepo *labelRepo.LabelRepository, activityRepo *activityRepo.ActivityRepository) *LabelHandler {
	return &LabelHandler{labelRepo: labelRepo, activityRepo: activityRepo}
}

func (h *LabelHandler) CreateLabel(c *gin.Context) {
	boardID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var req dto.CreateLabelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	label := &labelEntity.Label{BoardID: boardID, Name: req.Name, Color: req.Color}
	if label.Color == "" {
		label.Color = "#666666"
	}
	id, err := h.labelRepo.Save(label)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": gin.H{"id": id}})
}

func (h *LabelHandler) ListLabels(c *gin.Context) {
	boardID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	labels, err := h.labelRepo.FindByBoardID(boardID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": labels})
}

func (h *LabelHandler) UpdateLabel(c *gin.Context) {
	labelID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var req dto.UpdateLabelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	label, err := h.labelRepo.FindByID(labelID)
	if err != nil || label == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "标签不存在"})
		return
	}
	if req.Name != "" {
		label.Name = req.Name
	}
	if req.Color != "" {
		label.Color = req.Color
	}
	if err := h.labelRepo.Update(label); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": label})
}

func (h *LabelHandler) DeleteLabel(c *gin.Context) {
	labelID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.labelRepo.Delete(labelID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

func NewMemberHandler(memberRepo *memberRepo.MemberRepository, activityRepo *activityRepo.ActivityRepository) *MemberHandler {
	return &MemberHandler{memberRepo: memberRepo, activityRepo: activityRepo}
}

func (h *MemberHandler) AddMember(c *gin.Context) {
	boardID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var req dto.AddMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	role := req.Role
	if role == "" {
		role = "member"
	}
	member := &memberEntity.Member{BoardID: boardID, UserID: req.UserID, Role: role}
	if err := h.memberRepo.Save(member); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "成员添加成功"})
}

func (h *MemberHandler) ListMembers(c *gin.Context) {
	boardID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	members, err := h.memberRepo.FindByBoardID(boardID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": members})
}

func (h *MemberHandler) UpdateMemberRole(c *gin.Context) {
	boardID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	userID, _ := strconv.ParseInt(c.Param("user_id"), 10, 64)
	var req dto.UpdateMemberRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.memberRepo.UpdateRole(boardID, userID, req.Role); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "角色更新成功"})
}

func (h *MemberHandler) RemoveMember(c *gin.Context) {
	boardID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	userID, _ := strconv.ParseInt(c.Param("user_id"), 10, 64)
	if err := h.memberRepo.Delete(boardID, userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "成员移除成功"})
}

func NewCommentHandler(commentRepo *commentRepo.CommentRepository, activityRepo *activityRepo.ActivityRepository) *CommentHandler {
	return &CommentHandler{commentRepo: commentRepo, activityRepo: activityRepo}
}

func (h *CommentHandler) CreateComment(c *gin.Context) {
	userID := c.GetInt64("user_id")
	cardID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var req dto.CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	comment := &commentEntity.Comment{CardID: cardID, UserID: userID, Content: req.Content}
	id, err := h.commentRepo.Save(comment)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": gin.H{"id": id}})
}

func (h *CommentHandler) ListComments(c *gin.Context) {
	cardID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	comments, total, err := h.commentRepo.FindByCardID(cardID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": comments, "total": total})
}

func (h *CommentHandler) DeleteComment(c *gin.Context) {
	commentID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.commentRepo.Delete(commentID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

func NewChecklistHandler(checklistRepo *checklistRepo.ChecklistRepository, activityRepo *activityRepo.ActivityRepository) *ChecklistHandler {
	return &ChecklistHandler{checklistRepo: checklistRepo, activityRepo: activityRepo}
}

func (h *ChecklistHandler) CreateChecklist(c *gin.Context) {
	cardID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var req dto.CreateChecklistRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	position := 0
	if req.Position != nil {
		position = *req.Position
	}
	checklist := &checklistEntity.Checklist{CardID: cardID, Title: req.Title, Position: position}
	id, err := h.checklistRepo.Save(checklist)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": gin.H{"id": id}})
}

func (h *ChecklistHandler) ListChecklists(c *gin.Context) {
	cardID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	checklists, err := h.checklistRepo.FindByCardID(cardID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": checklists})
}

func (h *ChecklistHandler) DeleteChecklist(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.checklistRepo.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

func (h *ChecklistHandler) CreateChecklistItem(c *gin.Context) {
	checklistID, _ := strconv.ParseInt(c.Param("checklist_id"), 10, 64)
	var req dto.CreateChecklistItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	position := 0
	if req.Position != nil {
		position = *req.Position
	}
	item := &checklistEntity.ChecklistItem{ChecklistID: checklistID, Content: req.Content, Position: position}
	id, err := h.checklistRepo.SaveItem(item)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": gin.H{"id": id}})
}

func (h *ChecklistHandler) ToggleChecklistItem(c *gin.Context) {
	itemID, _ := strconv.ParseInt(c.Param("item_id"), 10, 64)
	item := &checklistEntity.ChecklistItem{ID: itemID, IsChecked: true}
	if err := h.checklistRepo.UpdateItem(item); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "更新成功"})
}

func (h *ChecklistHandler) DeleteChecklistItem(c *gin.Context) {
	itemID, _ := strconv.ParseInt(c.Param("item_id"), 10, 64)
	if err := h.checklistRepo.DeleteItem(itemID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

func NewSprintHandler(sprintRepo *sprintRepo.SprintRepository, activityRepo *activityRepo.ActivityRepository) *SprintHandler {
	return &SprintHandler{sprintRepo: sprintRepo, activityRepo: activityRepo}
}

func (h *SprintHandler) CreateSprint(c *gin.Context) {
	boardID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var req dto.CreateSprintRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	sprint := &sprintEntity.Sprint{BoardID: boardID, Name: req.Name, Goal: req.Goal, Status: "planning", StartDate: req.StartDate, EndDate: req.EndDate}
	id, err := h.sprintRepo.Save(sprint)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": gin.H{"id": id}})
}

func (h *SprintHandler) ListSprints(c *gin.Context) {
	boardID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	sprints, err := h.sprintRepo.FindByBoardID(boardID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": sprints})
}

func (h *SprintHandler) StartSprint(c *gin.Context) {
	sprintID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	sprint, err := h.sprintRepo.FindByID(sprintID)
	if err != nil || sprint == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "迭代不存在"})
		return
	}
	if sprint.Status != "planning" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "只有规划中的迭代才能启动"})
		return
	}
	sprint.Start()
	if err := h.sprintRepo.Update(sprint); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "迭代已启动"})
}

func (h *SprintHandler) CompleteSprint(c *gin.Context) {
	sprintID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	sprint, err := h.sprintRepo.FindByID(sprintID)
	if err != nil || sprint == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "迭代不存在"})
		return
	}
	if sprint.Status != "active" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "只有进行中的迭代才能完成"})
		return
	}
	sprint.Complete()
	if err := h.sprintRepo.Update(sprint); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "迭代已完成"})
}

func (h *SprintHandler) AddCardToSprint(c *gin.Context) {
	sprintID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var req dto.SprintCardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.sprintRepo.AddCard(sprintID, req.CardID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "卡片添加成功"})
}

func (h *SprintHandler) RemoveCardFromSprint(c *gin.Context) {
	sprintID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	cardID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.sprintRepo.RemoveCard(sprintID, cardID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "卡片移除成功"})
}

func (h *SprintHandler) DeleteSprint(c *gin.Context) {
	sprintID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.sprintRepo.Delete(sprintID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

func NewActivityHandler(activityRepo *activityRepo.ActivityRepository) *ActivityHandler {
	return &ActivityHandler{activityRepo: activityRepo}
}

func (h *ActivityHandler) ListActivities(c *gin.Context) {
	boardID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	activities, total, err := h.activityRepo.FindByBoardID(boardID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": activities, "total": total})
}

func NewAttachmentHandler(attachmentRepo *attachmentRepo.AttachmentRepository, activityRepo *activityRepo.ActivityRepository) *AttachmentHandler {
	return &AttachmentHandler{attachmentRepo: attachmentRepo, activityRepo: activityRepo}
}

func (h *AttachmentHandler) ListAttachments(c *gin.Context) {
	cardID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	attachments, err := h.attachmentRepo.FindByCardID(cardID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": attachments})
}

func (h *AttachmentHandler) DeleteAttachment(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	if err := h.attachmentRepo.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}
