package api

import (
	"net/http"

	"tiktuk/internal/usecase/user"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userUC *user.UserUC
}

func NewUserHandler(uc *user.UserUC) *UserHandler {
	if uc == nil {
		panic("NewUserHandler:uc为nil")
	}
	return &UserHandler{
		userUC: uc,
	}
}

// 运营商等信息应该由号码本身来判断,通过调用 PhoneNumber 的方法来检查
func (h *UserHandler) register(c *gin.Context) {
	var form RegisterDto

	err := c.ShouldBind(&form)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code: 40000,
			Msg:  "请求时发生未知错误",
		})
		// 这里需要手动返回对吧
		return
	}
	in := user.RegisterInput{
		PhoneNumber:form.PhoneNumber,
		Username: form.Username,
	} 
	err := h.userUC.ValidateAndRegister(c.Request.Context(), in)
	if err!=nil{
		// TODO: 这里理应对错误类型进行判断!
		c.JSON(http.StatusInternalServerError,Response{
			Code:
		})
	}
	c.JSON(http.StatusAccepted, Response{
		Code: 0,
		Msg:  "测试阶段,跑通了!",
	})
}
