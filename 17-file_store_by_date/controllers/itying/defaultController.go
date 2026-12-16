package itying

import (
	"17-file_store_by_date/models"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type DefaultController struct {
}

func (con DefaultController) Index(c *gin.Context) {
	fmt.Println(models.UnixToTime(1629788564))
	// http://localhost:8081/
	c.HTML(http.StatusOK, "default/index.html", gin.H{
		"msg": "我是一个msg",
		"t":   1629788564,
	})
}

func (con DefaultController) News(c *gin.Context) {
	// http://localhost:8081/news
	c.String(200, "News")
}
