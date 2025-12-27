package dao

import (
	"homework/internal/model"
)

func CreateBlog(b *model.Blog) error {

	err := DB.Create(b).Error
	return err
}

func GetAllBlogs() ([]*model.Blog, error) {
	var blogs []*model.Blog
	if err := DB.Find(&blogs).Error; err != nil {
		return nil, err
	}
	return blogs, nil
}

func GetAllBlogsById(id uint) (*model.Blog, error) {
	var blog *model.Blog
	if err := DB.Find(&blog).Where("id=?", id).Error; err != nil {
		return nil, err
	}
	return blog, nil
}

func DeleteBlog(id uint) error {
	var blog *model.Blog
	err := DB.Where("id =?", id).Delete(&blog).Error
	return err
}

func UpdateBlogById(b *model.Blog, userId uint) error {
	err := DB.Model(&b).Select("title", "body").Where("user_id=? and id=?", userId, b.ID).Updates(&b).Error
	return err
}
