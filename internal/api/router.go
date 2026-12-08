package api

import "github.com/gin-gonic/gin"

func (uh *UserHandler) NewUserAPIRouter(r gin.IRouter) {
	user := r.Group("/user")
	{
		user.POST("/register", uh.register)
		user.POST("/info", uh.getUserInfo)
	}
}
