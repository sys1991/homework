package service

import (
	"homework/internal/dao"
	"homework/internal/model"
)

func CreateComment(comment *model.Comment) error {
	return dao.CreateComment(comment)
}

func GetBlogCommentByBlogId(id uint) ([]*model.Comment, error) {
	return dao.GetBlogCommentByBlogId(id)
}

func UpdateBlogComment(comment model.Comment) error {
	return dao.UpdateBlogComment(comment)
}

func DeleteBlogComment(comment model.Comment) error {
	return dao.DeleteBlogComment(comment)
}
