package routers

import "github.com/gin-gonic/gin"

func AdminRoutersInit(r *gin.Engine) {
	adminRouters := r.Group("/admin")
	{
		adminRouters.GET("/", func(c *gin.Context) {
			// http://localhost:8081/admin/
			c.String(200, "后台首页")
		})
		adminRouters.GET("/user", func(c *gin.Context) {
			// http://localhost:8081/admin/user
			c.String(200, "用户列表")
		})
		adminRouters.GET("/article", func(c *gin.Context) {
			// http://localhost:8081/admin/article
			c.String(200, "新闻列表")
		})
	}
}
