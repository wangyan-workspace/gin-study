package admin

import "github.com/gin-gonic/gin"

type UserController struct {
	BaseController
}

func (con UserController) Index(c *gin.Context) {
	// http://localhost:8081/admin/user
	con.success(c)
}

func (con UserController) Add(c *gin.Context) {
	// http://localhost:8081/admin/user/add
	c.String(200, "用户列表-add----")
}

func (con UserController) Edit(c *gin.Context) {
	// http://localhost:8081/admin/user/edit
	c.String(200, "用户列表-Edit----")
}
