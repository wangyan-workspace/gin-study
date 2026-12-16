package itying

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type DefaultController struct {
}

func (con DefaultController) Index(c *gin.Context) {
	// 设置cookie
	c.SetCookie("username", "zhangsan", 3600, "/", "localhost", false, true)

	// 过期时间延时
	c.SetCookie("hobby", "sing", 5, "/", "localhost", false, true)
	// http://localhost:8081/
	c.HTML(http.StatusOK, "default/index.html", gin.H{
		"msg": "我是一个msg",
		"t":   1629788564,
	})
}

func (con DefaultController) News(c *gin.Context) {
	// 获取cookie
	username, _ := c.Cookie("username")
	hobby, _ := c.Cookie("hobby")
	c.String(http.StatusOK, "username=%v----hobby=%v", username, hobby)
}

func (con DefaultController) Shop(c *gin.Context) {
	// 获取cookie
	username, _ := c.Cookie("username")
	hobby, _ := c.Cookie("hobby")
	c.String(http.StatusOK, "username=%v----hobby=%v", username, hobby)
}

func (con DefaultController) DeleteCookie(c *gin.Context) {
	// 删除cookie
	c.SetCookie("username", "zhangsan", -1, "/", "localhost", false, true)
	c.String(http.StatusOK, "删除cookie成功")
}
