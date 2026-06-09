package router

import (
	"bluebell/controller"
	"bluebell/logger"
	"bluebell/middleware"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func SetupRouter(mode string) *gin.Engine{
	if mode==gin.ReleaseMode{
		gin.SetMode(gin.ReleaseMode)//gin设置为发布模式
	}

	r:=gin.New()
	r.Use(logger.GinLogger(),logger.GinRecovery(true))

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	v1:=r.Group("/api/v1")

	v1.POST("/signup",controller.SignUpHandler)
	v1.POST("/login",controller.LoginHandler)
	v1.Use(middleware.JWTAuthMiddleware())
	{
		v1.GET("/community",controller.CommunityHandler)
		v1.GET("/community/:id",controller.CommunityDetailHandler)

		v1.POST("/post",controller.CreatePostHandler)
		v1.GET("/post/:id",controller.GetPostDetailHandler)
		v1.GET("/posts",controller.GetPostListHandler)
		v1.POST("/vote",controller.PostVoteController)

		v1.GET("/posts2",controller.GetPostListHandler2)
	}


	return r
}