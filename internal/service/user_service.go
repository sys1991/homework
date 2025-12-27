package service

import (
	"errors"
	"homework/internal/dao"
	"homework/internal/model"
	"homework/internal/pkg/password"
)

var (
	ErrUserNotFound  = errors.New("用户不存在")
	ErrPasswordWrong = errors.New("密码错误")
)

func CreateUser(username, pwd string) error {
	_, err := dao.GetUserByName(username)
	if err == nil {
		return errors.New("用户名存在")
	}

	// 1. 密码加密
	hash, err := password.HashPassword(pwd)
	if err != nil {
		return err
	}

	user := &model.User{
		Username: username,
		Password: hash,
	}
	return dao.CreateUser(user)
}

func Login(username, pwd string) (*model.User, error) {
	user, err := dao.GetUserByName(username)
	if err != nil {
		return nil, ErrUserNotFound
	}

	if !password.CheckPassword(user.Password, pwd) {
		return nil, ErrPasswordWrong
	}

	return user, nil
}
func GetUserList() ([]*model.User, error) {
	return dao.GetUserList()
}
