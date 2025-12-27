package service

import (
	"errors"
	"homework/internal/dao"
	"homework/internal/model"
)

func CreateBlog(title string, body string, userId uint) error {
	b := model.Blog{
		Title:  title,
		Body:   body,
		UserId: userId,
	}
	return dao.CreateBlog(&b)

}

func GetAllBlogs() ([]*model.Blog, error) {
	blogs, err := dao.GetAllBlogs()
	if err != nil {
		return nil, err
	}
	return blogs, nil
}

func DeleteBlog(id uint, userid uint) error {
	blog, err := dao.GetAllBlogsById(id)
	if err != nil {
		return err
	}
	if blog.UserId == userid {

		return dao.DeleteBlog(id)
	}

	return errors.New("not found blog")
}

func UpdateBlogById(b *model.Blog, userid uint) error {
	blog, err := dao.GetAllBlogsById(b.ID)
	if err != nil {
		return err
	}
	if blog.UserId == userid {

		return dao.UpdateBlogById(b, userid)
	}

	return errors.New("not found blog")
}
