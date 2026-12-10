package admin

import "github.com/gin-gonic/gin"

type ArticleController struct {
	BaseController
}

func (con ArticleController) Index(c *gin.Context) {
	// http://localhost:8081/admin/article
	con.success(c)
}

func (con ArticleController) Add(c *gin.Context) {
	// http://localhost:8081/admin/article/add
	c.String(200, "文章列表-add----")
}

func (con ArticleController) Edit(c *gin.Context) {
	// http://localhost:8081/admin/article/edit
	c.String(200, "文章列表-Edit----")
}
