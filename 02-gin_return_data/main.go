package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Article struct {
	Title   string `json:"title"`
	Desc    string `json:"desc"`
	Content string `json:"content"`
}

func main() {
	// 创建一个默认的路由引擎
	r := gin.Default()

	// 配置模板的文件
	r.LoadHTMLGlob("templates/*")

	//配置路由
	r.GET("/", func(c *gin.Context) {
		c.String(http.StatusOK, "值:%v", "你好gin")
	})

	// 返回一个Json(自己拼接 JSON)
	r.GET("/json1", func(c *gin.Context) {
		c.JSON(http.StatusOK, map[string]interface{}{
			"success": true,
			"msg":     "你好gin",
		})
	})

	r.GET("/json2", func(c *gin.Context) {
		// gin.H 是 map[string]interface{}的缩写
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"msg":     "你好gin",
		})
	})

	// 返回一个Json(使用结构体)
	r.GET("/json3", func(c *gin.Context) {
		a := &Article{
			Title:   "我是一个标题",
			Desc:    "描述",
			Content: "测试内容",
		}
		c.JSON(http.StatusOK, a)
	})

	// 响应Jsonp请求
	// http://localhost:8000/jsonp?callback=xxxx
	// xxxx({"title":"我是一个标题-jsonp","desc":"描述","content":"测试内容"});
	r.GET("/jsonp", func(c *gin.Context) {
		a := &Article{
			Title:   "我是一个标题-jsonp",
			Desc:    "描述",
			Content: "测试内容",
		}
		c.JSONP(http.StatusOK, a)
	})

	// XML
	r.GET("/xml", func(c *gin.Context) {
		c.XML(http.StatusOK, gin.H{
			"success": true,
			"msg":     "你好gin 我是一个xml",
		})
	})

	// 渲染模版
	r.GET("/news", func(c *gin.Context) {
		// 记得一定要在最上方引入 r.LoadHTMLGlob("templates/*") 不然会报错
		c.HTML(http.StatusOK, "news.html", gin.H{
			"title": "我是后台数据",
		})
	})

	r.GET("/goods", func(c *gin.Context) {
		c.HTML(http.StatusOK, "goods.html", gin.H{
			"title": "我是商品页面",
			"price": 100,
		})
	})

	r.Run(":8000") // 启动一个web服务
}
