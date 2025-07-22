package main

import (
	"fmt"
	"log"

	"ainotes/internal/api"
	"ainotes/internal/config"
	"ainotes/internal/model"
	"ainotes/internal/service"
	"ainotes/pkg/database"
	"ainotes/pkg/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化配置
	config.InitConfig()

	// 设置gin模式
	gin.SetMode(config.Config.Server.Mode)

	// 初始化数据库连接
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

	// 自动迁移数据库表
	if err := database.DB.AutoMigrate(&model.User{}, &model.Note{}); err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}

	// 创建gin引擎
	r := gin.Default()

	// 配置跨域中间件
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// 创建服务实例
	userService := service.NewUserService(database.DB)
	noteService := service.NewNoteService(database.DB)

	// 创建API处理器
	userHandler := api.NewUserHandler(userService)
	noteHandler := api.NewNoteHandler(noteService)
	aiHandler := api.NewAIHandler()

	// 注册路由
	v1 := r.Group("/api/v1")
	{
		// 公开路由
		v1.POST("/user/register", userHandler.Register)
		v1.POST("/user/login", userHandler.Login)

		// 需要认证的路由
		auth := v1.Group("/")
		auth.Use(middleware.JWTAuth())
		{
			// 用户相关
			auth.GET("/user/info", userHandler.GetUserInfo)

			// 笔记相关
			auth.POST("/notes", noteHandler.CreateNote)                           // 创建笔记
			auth.GET("/notes", noteHandler.GetNotes)                              // 获取笔记列表
			auth.GET("/notes/:id", noteHandler.GetNote)                           // 获取单个笔记
			auth.PUT("/notes/:id", noteHandler.UpdateNote)                        // 更新笔记
			auth.DELETE("/notes/:id", noteHandler.DeleteNote)                     // 删除笔记
			auth.GET("/notes/search", noteHandler.SearchNotes)                    // 搜索笔记
			auth.GET("/notes/category/:category", noteHandler.GetNotesByCategory) // 根据分类获取笔记

			// AI相关
			auth.POST("/ai/summary", aiHandler.GenerateSummary) // 生成笔记摘要
			auth.POST("/ai/tags", aiHandler.GenerateTags)       // 生成笔记标签
			auth.POST("/ai/chat", aiHandler.Chat)               // AI聊天
		}
	}

	// 启动服务器
	addr := fmt.Sprintf(":%d", config.Config.Server.Port)
	if err := r.Run(addr); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}
