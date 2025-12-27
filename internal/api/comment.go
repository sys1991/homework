package api

import (
	"homework/internal/model"
	"homework/internal/pkg/errno"
	"homework/internal/pkg/response"
	"homework/internal/service"

	"github.com/gin-gonic/gin"
)

type createComment struct {
	Message string `json:"message" binding:"required"`
	BlogId  uint   `json:"blog_id" binding:"required"`
}

func CreateBlogComment(c *gin.Context) {
	var req *createComment
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errno.InvalidParam, "参数错误")
	}
	value, _ := c.Get("user_id")
	if v, ok := value.(uint); ok {
		var comment = model.Comment{
			UserId:  v,
			Message: req.Message,
			BlogId:  req.BlogId,
		}
		err := service.CreateComment(&comment)
		if err != nil {
			response.Fail(c, errno.InternalError, err.Error())
		}
		response.Success(c, "create comment successfully")
	}
}

type GetComment struct {
	BlogId uint `json:"blog_id" binding:"required"`
}

func GetBlogCommentByBlogId(c *gin.Context) {
	var req *GetComment
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errno.InvalidParam, "参数错误")
	}
	comments, err := service.GetBlogCommentByBlogId(req.BlogId)
	if err != nil {
		response.Fail(c, errno.InternalError, err.Error())
	}
	response.Success(c, comments)
}

type updateComment struct {
	ID      uint   `json:"id" binding:"required"`
	Message string `json:"message" binding:"required"`
}

func UpdateBlogComment(c *gin.Context) {
	var req *updateComment
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errno.InvalidParam, "参数错误")
	}
	value, _ := c.Get("user_id")
	if v, ok := value.(uint); ok {
		var comment = model.Comment{
			UserId:  v,
			Message: req.Message,
			ID:      req.ID,
		}
		err := service.UpdateBlogComment(comment)
		if err != nil {
			response.Fail(c, errno.InternalError, err.Error())
		}
		response.Success(c, "update comment successfully")
	}
}

type DeleteComment struct {
	Id uint `json:"id" binding:"required"`
}

func DeleteBlogComment(c *gin.Context) {
	var req *DeleteComment
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errno.InvalidParam, "参数错误")
	}
	value, _ := c.Get("user_id")
	if v, ok := value.(uint); ok {
		var comment = model.Comment{
			ID:     req.Id,
			UserId: v,
		}
		err := service.DeleteBlogComment(comment)
		if err != nil {
			response.Fail(c, errno.InternalError, err.Error())
		}
		response.Success(c, "delete comment successfully")
	}
}
