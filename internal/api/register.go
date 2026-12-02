package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// 运营商等信息应该由号码本身来判断,通过调用 PhoneNumber 的方法来检查
func register(c *gin.Context) {
	var form RegisterDto

	err := c.ShouldBind(&form)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code: 40000,
			Msg:  "请求时发生未知错误",
		})
	}
}

func routing() {
	router := gin.Default()

	router.POST("/register", register)
}
