package main

import (
	"bark-pusher/api"
	"bark-pusher/config"
	"bark-pusher/db"
	"bark-pusher/scheduler"

	"github.com/gin-gonic/gin"
)

func main() {
	// 加载配置
	config.LoadConfig()

	// 初始化数据库
	db.InitDB()

	// 启动后台任务调度器
	go scheduler.Start()

	// 创建 Gin 引擎
	r := gin.Default()

	// 加载HTML模板
	r.LoadHTMLGlob("templates/*")

	// 设置一个路由来提供Web页面
	r.GET("/", func(c *gin.Context) {
		c.HTML(200, "index.html", nil)
	})

	// 注册API路由
	apiRoutes := r.Group("/api")
	{
		apiRoutes.GET("/tasks", api.GetTasks)
		apiRoutes.POST("/tasks", api.CreateTask)
		apiRoutes.PUT("/tasks/:id", api.UpdateTask)
		apiRoutes.DELETE("/tasks/:id", api.DeleteTask)
	}

	// 启动服务器，使用配置中的端口
	r.Run(":" + config.Cfg.ServerPort)
}
