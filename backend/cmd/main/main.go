package main

import (
	"ainotes/internal/api"
	"ainotes/internal/config"
	"ainotes/internal/service"
	"ainotes/pkg/database"
	"ainotes/pkg/middleware"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化配置
	config.InitConfig()

	// 设置gin模式
	gin.SetMode(config.Config.Server.Mode)

	// 初始化数据库
	dbConfig := &database.Config{
		Host:         config.Config.Database.Host,
		Port:         config.Config.Database.Port,
		Username:     config.Config.Database.Username,
		Password:     config.Config.Database.Password,
		DBName:       config.Config.Database.DBName,
		Charset:      config.Config.Database.Charset,
		ParseTime:    config.Config.Database.ParseTime,
		Loc:          config.Config.Database.Loc,
		MaxIdleConns: config.Config.Database.MaxIdleConns,
		MaxOpenConns: config.Config.Database.MaxOpenConns,
	}

	if err := database.InitMySQL(dbConfig); err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}

	// 自动迁移数据库表结构（已手动创建表结构，暂时禁用）
	// if err := database.DB.AutoMigrate(&model.User{}, &model.Category{}, &model.Note{}, &model.VectorModel{}, &model.ChatSession{}, &model.ChatMessage{}, &model.Podcast{}, &model.MindMap{}); err != nil {
	// 	log.Fatalf("数据库迁移失败: %v", err)
	// }

	// 初始化服务
	userService := service.NewUserService(database.DB)
	aiService := service.NewAIService()
	ragService := service.NewRAGService(database.DB, aiService)
	categoryService := service.NewCategoryService(database.DB)
	uploadService := service.NewUploadService()
	chatSessionService := service.NewChatSessionService()

	// 创建播客服务（先创建，因为TTS服务需要它）
	podcastService := service.NewPodcastService(database.DB, nil) // 临时传入nil，稍后设置

	// 创建TTS服务
	ttsService := service.NewTTSService(database.DB, podcastService)

	// 设置播客服务的TTS服务引用
	podcastService.SetTTSService(ttsService)

	// 创建思维导图服务
	mindMapService := service.NewMindMapService(database.DB, aiService)

	// 创建笔记服务
	noteService := service.NewNoteService(database.DB, ragService, aiService, ttsService, podcastService, mindMapService)

	// 初始化处理器
	userHandler := api.NewUserHandler(userService)
	noteHandler := api.NewNoteHandler(noteService)
	aiHandler := api.NewAIHandler(aiService, ragService, chatSessionService, noteService)
	ragHandler := api.NewRAGHandler(ragService)
	mindMapHandler := api.NewMindMapHandler(mindMapService)
	categoryHandler := api.NewCategoryHandler(categoryService)
	uploadHandler := api.NewUploadHandler(uploadService)
	chatSessionHandler := api.NewChatSessionHandler(chatSessionService)
	ttsHandler := api.NewTTSHandler(ttsService, noteService, podcastService)
	podcastHandler := api.NewPodcastHandler(podcastService, noteService)

	// 设置路由
	r := gin.Default()
	r.Use(middleware.Cors())

	// 静态文件服务
	r.Static("/uploads", "./uploads")

	v1 := r.Group("/api/v1")
	{
		// 用户相关路由
		v1.POST("/wechat/login", userHandler.WeChatLogin)

		// 新增：获取当前用户信息（需认证）
		auth := v1.Group("/")
		auth.Use(middleware.JWTAuth())
		auth.GET("/user/profile", userHandler.GetUserInfo)
		auth.PUT("/user/profile", userHandler.UpdateUserProfile)
		auth.PUT("/user/ai-background", userHandler.UpdateAIBackground)
		auth.POST("/user/avatar", userHandler.UploadAvatar)

		// 需要认证的路由
		auth = v1.Group("/")
		auth.Use(middleware.JWTAuth())
		{
			// 笔记相关
			auth.GET("/notes", noteHandler.GetNotes)
			auth.POST("/notes", noteHandler.CreateNote)
			auth.POST("/notes/from-url", noteHandler.CreateNoteFromURL)
			auth.GET("/notes/:id", noteHandler.GetNoteByID)
			auth.GET("/notes/:id/vector-status", noteHandler.GetNoteVectorStatus)
			auth.GET("/notes/vector-queue-status", noteHandler.GetVectorQueueStatus)
			auth.PUT("/notes/:id", noteHandler.UpdateNote)
			auth.DELETE("/notes/:id", noteHandler.DeleteNote)
			auth.POST("/notes/fetch-content", noteHandler.FetchContentFromURL)

			// 回收站相关
			auth.GET("/notes/deleted", noteHandler.GetDeletedNotes)
			auth.POST("/notes/:id/restore", noteHandler.RestoreNote)
			auth.DELETE("/notes/:id/permanent", noteHandler.PermanentlyDeleteNote)
			auth.POST("/notes/batch/restore", noteHandler.BatchRestoreNotes)
			auth.POST("/notes/batch/permanent-delete", noteHandler.BatchPermanentlyDeleteNotes)

			// AI相关
			auth.POST("/ai/summary", aiHandler.GenerateSummary)
			auth.GET("/ai/summary/:id", aiHandler.GetNoteSummary)
			auth.POST("/ai/chat", aiHandler.Chat)
			auth.POST("/ai/chat/stream", aiHandler.ChatStream)
			auth.POST("/ai/polish", aiHandler.Polish)
			auth.POST("/ai/ocr", aiHandler.OCR)
			auth.POST("/ai/speech-to-text", aiHandler.SpeechToText)

			// RAG相关
			auth.POST("/rag/query", ragHandler.RAGQuery)
			auth.GET("/rag/search", ragHandler.SearchNotes)
			auth.POST("/rag/vectors/:id", ragHandler.UpdateNoteVectors)
			auth.POST("/rag/vectors/batch", ragHandler.BatchUpdateVectors)
			auth.POST("/rag/vectors/missing", ragHandler.UpdateMissingVectors)

			// 思维导图相关
			auth.POST("/mindmap", mindMapHandler.GenerateMindMap)
			auth.POST("/mindmap/regenerate", mindMapHandler.RegenerateMindMap)
			auth.PUT("/mindmap/update", mindMapHandler.UpdateMindMap)

			// 分类相关
			auth.GET("/categories", categoryHandler.GetCategories)
			auth.POST("/categories", categoryHandler.CreateCategory)
			auth.PUT("/categories/:id", categoryHandler.UpdateCategory)
			auth.DELETE("/categories/:id", categoryHandler.DeleteCategory)

			// 聊天会话相关
			auth.GET("/ai/sessions", chatSessionHandler.GetUserSessions)
			auth.POST("/ai/sessions", chatSessionHandler.CreateSession)
			auth.GET("/ai/sessions/default", chatSessionHandler.GetDefaultSession)
			auth.GET("/ai/sessions/:id/messages", chatSessionHandler.GetSessionMessages)
			auth.PUT("/ai/sessions/:id/title", chatSessionHandler.UpdateSessionTitle)
			auth.DELETE("/ai/sessions/:id", chatSessionHandler.DeleteSession)
			auth.GET("/ai/sessions/:id", chatSessionHandler.GetSession)

			// 文件上传相关
			auth.POST("/upload/image", uploadHandler.UploadImage)
			auth.POST("/upload/audio", uploadHandler.UploadAudio)

			// TTS相关
			auth.GET("/tts/voices", ttsHandler.GetVoices)
			auth.POST("/tts/generate", ttsHandler.GenerateSpeech)
			auth.GET("/tts/status/:noteId", ttsHandler.GetPodcastStatuses)

			// 播客相关
			auth.GET("/podcasts/notes/:noteId", podcastHandler.GetPodcast)
			auth.GET("/podcasts/notes/:noteId/all", podcastHandler.GetPodcasts)
		}
	}

	// WebSocket路由（不需要JWT认证，因为WebSocket连接时无法携带Authorization头）
	r.GET("/api/v1/ai/chat/stream/ws", aiHandler.ChatStreamWebSocket)

	// 启动服务器
	port := config.Config.Server.Port
	if port == 0 {
		port = 8080
	}

	log.Printf("服务器启动在 :%d", port)
	if err := r.Run(fmt.Sprintf("0.0.0.0:%d", port)); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}
