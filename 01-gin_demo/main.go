package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	// 创建一个默认的路由引擎
	r := gin.Default()

	//配置路由
	r.GET("/", func(c *gin.Context) {
		c.String(http.StatusOK, "值:%v", "你好gin")
	})

	r.GET("/news", func(c *gin.Context) {
		c.String(http.StatusOK, "我是新闻页面 111")
	})

	// 路由里面获取 Get 传值参数  http://localhost:8000/login?username=张三
	r.GET("/login", func(c *gin.Context) {
		username := c.Query("username")
		c.String(http.StatusOK, "用户名:%v", username)
	})

	// 动态路由  http://localhost:8000/user/20
	r.GET("/user/:uid", func(c *gin.Context) {
		uid := c.Param("uid")
		c.String(http.StatusOK, "userID=%s", uid)
	})

	r.POST("/add", func(c *gin.Context) {
		c.String(http.StatusOK, "这是一个post--主要用于增加数据")
	})

	r.PUT("/edit", func(c *gin.Context) {
		c.String(http.StatusOK, "这是一个put请求 主要用于编辑数据")
	})

	r.DELETE("/delete", func(c *gin.Context) {
		c.String(http.StatusOK, "这是一个DELETE请求 用于删除数据")
	})

	// r.Run()  启动 HTTP 服务，默认在 0.0.0.0:8080 启动服务
	r.Run(":8000") // 启动一个web服务
}
