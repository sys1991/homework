package router

import (
	"homework/internal/api"
	"homework/internal/middleware"

	"github.com/gin-gonic/gin"
)

func InitRouter() *gin.Engine {
	//r := gin.Default() //弃用gin.Default,因为它自带了日志和recovery的中间件，我再用自己定义的logger中间件，则会打印两遍日志
	r := gin.New()
	r.Use(middleware.Trace()) // 一定最先
	r.Use(middleware.Logger())
	r.Use(gin.Recovery())
	//Trace 先生成 trace_id
	//Logger 才能拿到 trace_id
	//Recovery 最后兜底

	limiter := middleware.NewLimiter(2, 4) // 每秒 5 个，最多突发 10

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	v1 := r.Group("/api/v1")
	{
		v1.POST("createUser", api.CreateUser)
		//v1.GET("getUserList", api.GetUserList)
		v1.POST("login", limiter.Middleware(), api.Login) //对登录限流单个IP每秒5次，最多10次

	}

	// 需要登录的接口
	auth := r.Group("/")
	auth.Use(middleware.JWTAuth())
	{
		auth.GET("/users", api.GetUserList)
		auth.POST("/createBlog", api.CreateBlog)
		auth.GET("/getAllBlogs", api.GetAllBlogs)
		auth.DELETE("/deleteBlog", api.DeleteBlog)
		auth.POST("/updateBlogById", api.UpdateBlogById)
		auth.POST("/createBlogComment", api.CreateBlogComment)
		auth.GET("/getBlogCommentByBlogId", api.GetBlogCommentByBlogId)
		auth.POST("/updateBlogComment", api.UpdateBlogComment)
		auth.DELETE("/deleteBlogComment", api.DeleteBlogComment)
	}

	return r
}
