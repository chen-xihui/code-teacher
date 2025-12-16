package router

import (
	"code-teacher/backend/user-service/controller"
	"code-teacher/backend/user-service/service"

	"github.com/gin-gonic/gin"
)

// SetupRouter 配置路由
func SetupRouter(userService *service.UserService) *gin.Engine {
	// 创建路由引擎
	r := gin.Default()

	// 创建控制器实例
	userController := controller.NewUserController(userService)

	// 公共路由组
	public := r.Group("/api/v1")
	{
		// 用户注册
		public.POST("/users/register", userController.Register)

		// 用户登录
		public.POST("/users/login", userController.Login)
	}

	// 私有路由组，需要认证
	private := r.Group("/api/v1")
	private.Use(controller.AuthMiddleware(userService))
	{
		// 获取用户信息
		private.GET("/users/profile", userController.GetProfile)

		// 更新用户信息
		private.PUT("/users/profile", userController.UpdateProfile)
	}

	return r
}
