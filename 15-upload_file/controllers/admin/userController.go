package admin

import (
	"net/http"
	"path"

	"github.com/gin-gonic/gin"
)

type UserController struct {
	BaseController
}

func (con UserController) Index(c *gin.Context) {
	// http://localhost:8081/admin/user
	c.String(200, "用户列表----")
}

func (con UserController) Add(c *gin.Context) {
	c.HTML(http.StatusOK, "admin/useradd.html", gin.H{})
}

func (con UserController) DoUpload(c *gin.Context) {
	username := c.PostForm("username")
	file, err := c.FormFile("face")

	// file.Filename 获取文件名称  aaa.jpg   ./static/upload/aaa.jpg
	// 上传文件到指定的目录
	dst := path.Join("./static/upload", file.Filename)
	if err == nil {
		c.SaveUploadedFile(file, dst)
	}

	c.JSON(http.StatusOK, gin.H{
		"success":  true,
		"message":  "上传成功",
		"username": username,
		"face":     file.Filename,
	})

}

func (con UserController) Edit(c *gin.Context) {
	// http://localhost:8081/admin/user/edit
	c.HTML(http.StatusOK, "admin/useredit.html", gin.H{})
}

func (con UserController) DoEdit(c *gin.Context) {
	username := c.PostForm("username")

	face1, err1 := c.FormFile("face1")
	// 上传文件到指定的目录
	dst1 := path.Join("./static/upload", face1.Filename)

	if err1 == nil {
		c.SaveUploadedFile(face1, dst1)
	}

	face2, err2 := c.FormFile("face2")
	// 上传文件到指定的目录
	dst2 := path.Join("./static/upload", face2.Filename)

	if err2 == nil {
		c.SaveUploadedFile(face2, dst2)
	}

	c.JSON(http.StatusOK, gin.H{
		"success":  true,
		"username": username,
		"dst1":     dst1,
		"dst2":     dst2,
	})
}
