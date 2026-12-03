package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Article struct {
	Title   string
	Content string
}

func main() {
	// 创建一个默认的路由引擎
	r := gin.Default()

	// 加载模板, 注意: 配置模板的文件
	r.LoadHTMLGlob("templates/*")

	//配置路由
	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{
			"title": "Hello Gin",
		})
	})

	r.GET("/news", func(c *gin.Context) {
		news := &Article{
			Title:   "新闻标题",
			Content: "新闻详情",
		}
		c.HTML(http.StatusOK, "news.html", gin.H{
			"title": "新闻页面",
			"news":  news,
		})
	})

	r.Run(":8000") // 启动一个web服务
}
