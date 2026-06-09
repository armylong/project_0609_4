package router

import (
	"database/sql"

	"github.com/gin-gonic/gin"

	"project-board_zzl/application/command"
	"project-board_zzl/application/query"
	activityRepo "project-board_zzl/domain/activity/repository"
	boardRepo "project-board_zzl/domain/board/repository"
	"project-board_zzl/domain/board/service"
	cardRepo "project-board_zzl/domain/card/repository"
	cardService "project-board_zzl/domain/card/service"
	columnRepo "project-board_zzl/domain/column/repository"
	exportRepo "project-board_zzl/domain/export/repository"
	exportService "project-board_zzl/domain/export/service"
	notificationRepo "project-board_zzl/domain/notification/repository"
	notificationService "project-board_zzl/domain/notification/service"
	searchRepo "project-board_zzl/domain/search/repository"
	attachmentRepo "project-board_zzl/domain/attachment/repository"
	checklistRepo "project-board_zzl/domain/checklist/repository"
	commentRepo "project-board_zzl/domain/comment/repository"
	labelRepo "project-board_zzl/domain/label/repository"
	memberRepo "project-board_zzl/domain/member/repository"
	sprintRepo "project-board_zzl/domain/sprint/repository"
	"project-board_zzl/infrastructure/config"
	"project-board_zzl/interfaces/handler"
	"project-board_zzl/interfaces/middleware"
)

func SetupRoutes(engine *gin.Engine, db *sql.DB, cfg *config.Config) {
	authMW := middleware.AuthMiddleware(cfg)
	adminMW := middleware.AdminMiddleware()

	boardRepoInst := boardRepo.NewBoardRepository(db)
	columnRepoInst := columnRepo.NewColumnRepository(db)
	cardRepoInst := cardRepo.NewCardRepository(db)
	labelRepoInst := labelRepo.NewLabelRepository(db)
	memberRepoInst := memberRepo.NewMemberRepository(db)
	commentRepoInst := commentRepo.NewCommentRepository(db)
	attachmentRepoInst := attachmentRepo.NewAttachmentRepository(db)
	activityRepoInst := activityRepo.NewActivityRepository(db)
	checklistRepoInst := checklistRepo.NewChecklistRepository(db)
	sprintRepoInst := sprintRepo.NewSprintRepository(db)
	notificationRepoInst := notificationRepo.NewNotificationRepository(db)
	searchRepoInst := searchRepo.NewSearchRepository(db)
	exportRepoInst := exportRepo.NewExportRepository(db)

	boardSvc := service.NewBoardDomainService(boardRepoInst, memberRepoInst)
	cardSvc := cardService.NewCardDomainService(cardRepoInst, columnRepoInst)
	notificationSvc := notificationService.NewNotificationDomainService(notificationRepoInst)
	exportSvc := exportService.NewExportDomainService(exportRepoInst)

	userCmd := command.NewUserCommand(db, cfg, boardRepoInst, memberRepoInst, activityRepoInst, boardSvc)
	boardCmd := command.NewBoardCommand(boardRepoInst, memberRepoInst, activityRepoInst, boardSvc)
	cardCmd := command.NewCardCommand(cardRepoInst, columnRepoInst, activityRepoInst, cardSvc)

	boardQueryInst := query.NewBoardQuery(db, boardRepoInst, columnRepoInst, cardRepoInst, labelRepoInst, memberRepoInst, commentRepoInst)

	userHandler := handler.NewUserHandler(userCmd, boardQueryInst, cfg)
	boardHandler := handler.NewBoardHandler(boardCmd, boardQueryInst)
	cardHandler := handler.NewCardHandler(cardCmd, boardQueryInst)
	labelHandler := handler.NewLabelHandler(labelRepoInst, activityRepoInst)
	memberHandler := handler.NewMemberHandler(memberRepoInst, activityRepoInst)
	commentHandler := handler.NewCommentHandler(commentRepoInst, activityRepoInst)
	attachmentHandler := handler.NewAttachmentHandler(attachmentRepoInst, activityRepoInst)
	checklistHandler := handler.NewChecklistHandler(checklistRepoInst, activityRepoInst)
	sprintHandler := handler.NewSprintHandler(sprintRepoInst, activityRepoInst)
	activityHandler := handler.NewActivityHandler(activityRepoInst)
	notificationHandler := handler.NewNotificationHandler(notificationRepoInst, notificationSvc)
	searchHandler := handler.NewSearchHandler(searchRepoInst)
	exportHandler := handler.NewExportHandler(exportRepoInst, exportSvc)

	engine.Use(middleware.CORSMiddleware())

	api := engine.Group("/api/v1")
	{
		authGroup := api.Group("/auth")
		{
			authGroup.POST("/register", userHandler.Register)
			authGroup.POST("/login", userHandler.Login)
		}

		users := api.Group("/users").Use(authMW)
		{
			users.GET("/profile", userHandler.GetProfile)
			users.PUT("/profile", userHandler.UpdateProfile)
			users.PUT("/password", userHandler.ChangePassword)
			users.GET("/search", userHandler.SearchUsers)
		}

		admin := api.Group("/admin").Use(authMW, adminMW)
		{
			admin.GET("/users", userHandler.ListUsers)
			admin.PUT("/users/:id/status", userHandler.ToggleUserStatus)
		}

		boards := api.Group("/boards").Use(authMW)
		{
			boards.POST("", boardHandler.CreateBoard)
			boards.GET("", boardHandler.ListBoards)
			boards.GET("/starred", boardHandler.GetStarredBoards)
			boards.GET("/search", boardHandler.SearchBoards)
			boards.GET("/:id", boardHandler.GetBoard)
			boards.PUT("/:id", boardHandler.UpdateBoard)
			boards.DELETE("/:id", boardHandler.DeleteBoard)
			boards.POST("/:id/star", boardHandler.ToggleStar)
			boards.GET("/:id/stats", boardHandler.GetBoardStats)

			boards.GET("/:id/labels", labelHandler.ListLabels)
			boards.POST("/:id/labels", labelHandler.CreateLabel)
			boards.PUT("/labels/:id", labelHandler.UpdateLabel)
			boards.DELETE("/labels/:id", labelHandler.DeleteLabel)

			boards.GET("/:id/members", memberHandler.ListMembers)
			boards.POST("/:id/members", memberHandler.AddMember)
			boards.PUT("/:id/members/:user_id", memberHandler.UpdateMemberRole)
			boards.DELETE("/:id/members/:user_id", memberHandler.RemoveMember)

			boards.GET("/:id/sprints", sprintHandler.ListSprints)
			boards.POST("/:id/sprints", sprintHandler.CreateSprint)

			boards.GET("/:id/activities", activityHandler.ListActivities)

			boards.GET("/:id/cards", cardHandler.ListCardsByBoard)
			boards.GET("/:id/cards/overdue", cardHandler.GetOverdueCards)

			boards.POST("/:id/exports", exportHandler.CreateExport)
			boards.POST("/:id/search/rebuild", searchHandler.RebuildIndex)
			boards.GET("/:id/search/popular", searchHandler.GetPopularKeywords)
		}

		cards := api.Group("/cards").Use(authMW)
		{
			cards.POST("", cardHandler.CreateCard)
			cards.GET("/:id", cardHandler.GetCard)
			cards.PUT("/:id", cardHandler.UpdateCard)
			cards.DELETE("/:id", cardHandler.DeleteCard)
			cards.PUT("/:id/move", cardHandler.MoveCard)
			cards.PUT("/:id/complete", cardHandler.CompleteCard)
			cards.PUT("/:id/reopen", cardHandler.ReopenCard)
			cards.POST("/:id/labels/:label_id", cardHandler.AddLabel)
			cards.DELETE("/:id/labels/:label_id", cardHandler.RemoveLabel)
			cards.POST("/:id/assignees", cardHandler.AddAssignee)
			cards.DELETE("/:id/assignees/:user_id", cardHandler.RemoveAssignee)

			cards.GET("/:id/comments", commentHandler.ListComments)
			cards.POST("/:id/comments", commentHandler.CreateComment)
			cards.DELETE("/comments/:id", commentHandler.DeleteComment)

			cards.GET("/:id/attachments", attachmentHandler.ListAttachments)
			cards.DELETE("/attachments/:id", attachmentHandler.DeleteAttachment)

			cards.GET("/:id/checklists", checklistHandler.ListChecklists)
			cards.POST("/:id/checklists", checklistHandler.CreateChecklist)
			cards.DELETE("/checklists/:id", checklistHandler.DeleteChecklist)
			cards.POST("/checklists/:checklist_id/items", checklistHandler.CreateChecklistItem)
			cards.PUT("/checklists/items/:item_id", checklistHandler.ToggleChecklistItem)
			cards.DELETE("/checklists/items/:item_id", checklistHandler.DeleteChecklistItem)
		}

		sprints := api.Group("/sprints").Use(authMW)
		{
			sprints.PUT("/:id/start", sprintHandler.StartSprint)
			sprints.PUT("/:id/complete", sprintHandler.CompleteSprint)
			sprints.POST("/:id/cards", sprintHandler.AddCardToSprint)
			sprints.DELETE("/:id/cards/:card_id", sprintHandler.RemoveCardFromSprint)
			sprints.DELETE("/:id", sprintHandler.DeleteSprint)
		}

		myCards := api.Group("/my").Use(authMW)
		{
			myCards.GET("/cards", cardHandler.ListMyCards)
		}

		notifications := api.Group("/notifications").Use(authMW)
		{
			notifications.GET("", notificationHandler.ListNotifications)
			notifications.GET("/unread", notificationHandler.ListUnreadNotifications)
			notifications.GET("/unread/count", notificationHandler.GetUnreadCount)
			notifications.PUT("/:id/read", notificationHandler.MarkAsRead)
			notifications.PUT("/read-all", notificationHandler.MarkAllAsRead)
			notifications.DELETE("/:id", notificationHandler.DeleteNotification)
			notifications.GET("/preferences", notificationHandler.GetPreference)
			notifications.PUT("/preferences", notificationHandler.UpdatePreference)
		}

		search := api.Group("/search").Use(authMW)
		{
			search.GET("", searchHandler.Search)
			search.GET("/cards", searchHandler.SearchCards)
		}

		exports := api.Group("/exports").Use(authMW)
		{
			exports.GET("", exportHandler.ListExports)
			exports.GET("/:id", exportHandler.GetExport)
			exports.DELETE("/:id", exportHandler.DeleteExport)
			exports.GET("/:id/download", exportHandler.DownloadExport)
		}
	}

	engine.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})
}
