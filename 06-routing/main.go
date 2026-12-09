package main

import (
	"encoding/xml"
	"fmt"
	"html/template"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type UserInfo struct {
	Username string `json:"username" form:"username"`
	Password string `json:"password" form:"password"`
}

type Article struct {
	Title   string `json:"title" xml:"title"`
	Content string `json:"content" xml:"content"`
}

// 时间戳转换成日期
func UnixToTime(timestamp int) string {
	fmt.Println(timestamp)
	t := time.Unix(int64(timestamp), 0)
	return t.Format("2006-01-02 15:04:05")
}

func main() {
	// 创建一个默认的路由引擎
	r := gin.Default()
	//自定义模板函数  注意要把这个函数放在加载模板前
	r.SetFuncMap(template.FuncMap{
		"UnixToTime": UnixToTime,
	})
	//加载模板 放在配置路由前面
	r.LoadHTMLGlob("templates/**/*")
	//配置静态web目录   第一个参数表示路由, 第二个参数表示映射的目录
	r.Static("/static", "./static")

	//Get 请求传值  http://localhost:8081/?username=zhangsan&age=20&page=1
	r.GET("/", func(c *gin.Context) {
		username := c.Query("username")
		age := c.Query("age")
		page := c.DefaultQuery("page", "1")

		c.JSON(http.StatusOK, gin.H{
			"username": username,
			"age":      age,
			"page":     page,
		})
	})

	// GET 请求传值 http://localhost:8081/article?id=30
	r.GET("/article", func(c *gin.Context) {
		id := c.DefaultQuery("id", "1")
		c.JSON(http.StatusOK, gin.H{
			"msg": "success",
			"id":  id,
		})
	})

	// 动态路由传值 http://localhost:8081/test/30
	r.GET("/test/:uid", func(c *gin.Context) {
		uid := c.Param("uid")
		c.JSON(http.StatusOK, gin.H{
			"msg": "success",
			"uid": uid,
		})
	})

	//post演示
	r.GET("/user", func(c *gin.Context) {
		c.HTML(http.StatusOK, "default/user.html", gin.H{})
	})

	//获取表单post过来的数据  获取 form 表单数据
	r.POST("/doAddUser1", func(c *gin.Context) {
		// 通过 c.PostForm 接收表单传过来的数据
		username := c.PostForm("username")
		password := c.PostForm("password")
		age := c.DefaultPostForm("age", "20")

		c.JSON(http.StatusOK, gin.H{
			"username": username,
			"password": password,
			"age":      age,
		})
	})

	// 获取 GET POST 传递的数据绑定到结构体

	// http://localhost:8081/getUser?username=zhangsan&password=1111

	// Get 传值绑定到结构体
	r.GET("/getUser", func(c *gin.Context) {
		user := &UserInfo{}

		if err := c.ShouldBind(&user); err == nil {
			fmt.Printf("%#v", user)
			c.JSON(http.StatusOK, user)
		} else {
			c.JSON(http.StatusOK, gin.H{
				"msg":   "error",
				"error": err.Error(),
			})
		}
	})

	// Post 传值绑定到结构体
	r.POST("/doAddUser2", func(c *gin.Context) {
		user := &UserInfo{}

		if err := c.ShouldBind(&user); err == nil {
			fmt.Printf("%#v", user)
			c.JSON(http.StatusOK, user)
		} else {
			c.JSON(http.StatusOK, gin.H{
				"msg":   "error",
				"error": err.Error(),
			})
		}
	})

	// 获取 Post Xml 数据
	r.POST("/xml", func(c *gin.Context) {
		article := &Article{}

		xmlSliceData, _ := c.GetRawData() //获取 c.Request.Body 读取请求数据

		fmt.Println(xmlSliceData)

		if err := xml.Unmarshal(xmlSliceData, &article); err == nil {
			c.JSON(http.StatusOK, article)
		} else {
			c.JSON(http.StatusBadRequest, gin.H{
				"err": err.Error(),
			})
		}
	})

	//后台
	r.GET("/admin", func(c *gin.Context) {
		c.HTML(http.StatusOK, "admin/index.html", gin.H{
			"title": "后台首页",
		})
	})

	// 启动服务 并指定端口
	r.Run(":8081")
}
