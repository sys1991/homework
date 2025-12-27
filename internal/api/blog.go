package api

import (
	"homework/internal/model"
	"homework/internal/pkg/errno"
	"homework/internal/pkg/response"
	"homework/internal/service"

	"github.com/gin-gonic/gin"
)

type CreateBlogRequest struct {
	Title string `json:"title" binding:"required"`
	Body  string `json:"body" binding:"required"`
}

func CreateBlog(c *gin.Context) {
	var req CreateBlogRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errno.InvalidParam, "参数绑定错误")
		return
	}
	value, _ := c.Get("user_id")
	if v, ok := value.(uint); ok {
		userId := v
		err := service.CreateBlog(req.Title, req.Body, userId)
		if err != nil {
			response.Fail(c, errno.InternalError, err.Error())
			return
		}
		response.Success(c, "created blog successfully")
	} else {
		response.Fail(c, errno.InternalError, "获取userId失败")
		return
	}
}

func GetAllBlogs(c *gin.Context) {
	blogs, err := service.GetAllBlogs()
	if err != nil {
		response.Fail(c, errno.InternalError, "查询失败")
		return
	}
	response.Success(c, blogs)
}

type delete struct {
	Id uint `json:"id" binding:"required"`
}

func DeleteBlog(c *gin.Context) {

	var req delete
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errno.InvalidParam, "参数绑定错误")
		return
	}
	value, _ := c.Get("user_id")
	if v, ok := value.(uint); ok {
		err := service.DeleteBlog(req.Id, v)
		if err != nil {
			response.Fail(c, errno.InternalError, "删除失败")
			return
		}
		response.Success(c, "blog delete successfully")
	} else {
		response.Fail(c, errno.InternalError, "获取userId失败")
		return
	}

}

type UpdateBlogRequest struct {
	Id    uint   `json:"id" binding:"required"`
	Title string `json:"title" binding:"required"`
	Body  string `json:"body" binding:"required"`
}

func UpdateBlogById(c *gin.Context) {

	var req *UpdateBlogRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errno.InvalidParam, "参数绑定错误")
		return
	}
	value, _ := c.Get("user_id")
	if v, ok := value.(uint); ok {
		var blog = model.Blog{
			ID:    req.Id,
			Title: req.Title,
			Body:  req.Body,
		}

		err := service.UpdateBlogById(&blog, v)
		if err != nil {
			response.Fail(c, errno.InternalError, "删除失败")
			return
		}
		response.Success(c, "blog update successfully")
	} else {
		response.Fail(c, errno.InternalError, "获取userId失败")
		return
	}

}
