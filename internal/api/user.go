package api

import (
	"errors"
	"homework/internal/pkg/errno"
	"homework/internal/pkg/jwt"
	"homework/internal/pkg/response"
	"homework/internal/service"

	"github.com/gin-gonic/gin"
)

type CreateUserRequest struct {
	Username string `json:"username" bing:"required"`
	Password string `json:"password" bing:"required"`
}

func CreateUser(c *gin.Context) {
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errno.InvalidParam, "参数错误")
		return
	}

	if err := service.CreateUser(req.Username, req.Password); err != nil {
		response.Fail(c, errno.InternalError, err.Error())
		return
	}

	//response.Success(c, gin.H{"message": "user created successfully"})
	response.Success(c, "user created successfully")

}

func GetUserList(c *gin.Context) {
	userId, _ := c.Get("user_id") // 从之前jwt验证的地方获取userId
	users, err := service.GetUserList()
	if err != nil {
		response.Fail(c, errno.InternalError, "查询失败")
		return
	}
	response.Success(c, gin.H{
		"users":   users,
		"total":   len(users),
		"user_id": userId,
	})

}

func Login(c *gin.Context) {
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, errno.InvalidParam, "参数错误")
	}
	user, err := service.Login(req.Username, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrUserNotFound):
			response.Fail(c, errno.UserNotFound, err.Error())
		case errors.Is(err, service.ErrPasswordWrong):
			response.Fail(c, errno.PasswordError, err.Error())
		default:
			response.Fail(c, errno.InternalError, "服务器错误")
		}
		return
	}
	token, err := jwt.GenerateToken(user.ID)
	if err != nil {
		response.Fail(c, errno.InternalError, "token生成失败")
		return
	}
	response.Success(c, gin.H{
		"token": token,
	})
}
