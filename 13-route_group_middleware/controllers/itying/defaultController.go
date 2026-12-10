package itying

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type DefaultController struct {
}

func (con DefaultController) Index(c *gin.Context) {
	// http://localhost:8081/
	c.HTML(http.StatusOK, "default/index.html", gin.H{
		"msg": "我是一个msg",
	})
}

func (con DefaultController) News(c *gin.Context) {
	// http://localhost:8081/news
	c.String(200, "News")
}
