package dao

import "homework/internal/model"

// 创建用户
func CreateUser(user *model.User) error {
	return DB.Create(user).Error
}

// 查询用户
func GetUserList() ([]*model.User, error) {
	var users []*model.User
	if err := DB.Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

// 根据用户名查用户信息
func GetUserByName(username string) (*model.User, error) {
	var user model.User
	if err := DB.Where("username = ?", username).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}
