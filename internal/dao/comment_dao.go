package dao

import "homework/internal/model"

func CreateComment(comment *model.Comment) error {
	return DB.Model(&comment).Create(comment).Error
}

func GetBlogCommentByBlogId(id uint) ([]*model.Comment, error) {
	var comments []*model.Comment
	if err := DB.Find(&comments).Where("blog_id=?", id).Error; err != nil {
		return nil, err
	}
	return comments, nil
}

func UpdateBlogComment(comment model.Comment) error {
	return DB.Model(comment).Select("message").Where("id=? and user_id=?", comment.ID, comment.UserId).Updates(comment).Error
}

func DeleteBlogComment(comment model.Comment) error {
	return DB.Model(comment).Where("id=? and user_id=?", comment.ID, comment.UserId).Delete(comment).Error
}
