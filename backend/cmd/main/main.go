package main

import (
	"fmt"
	"log"

	"ainotes/internal/api"
	"ainotes/internal/config"
	"ainotes/internal/model"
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
	if err := database.DB.AutoMigrate(&model.User{}); err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}

	// 查询用户
	var user model.User
	result := database.DB.Where("username = ?", "123").First(&user)
	if result.Error != nil {
		log.Printf("查询用户失败: %v", result.Error)
	} else {
		log.Printf("找到用户: ID=%d, 用户名=%s, 创建时间=%v", user.ID, user.Username, user.CreatedAt)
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

	// 创建API处理器
	userHandler := api.NewUserHandler()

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
			auth.GET("/user/info", userHandler.GetUserInfo)
		}
	}

	// 启动服务器
	addr := fmt.Sprintf(":%d", config.Config.Server.Port)
	if err := r.Run(addr); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}
