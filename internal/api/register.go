package api

import (
	"errors"
	"log"
	"net/http"

	userDM "tiktuk/internal/domain/user"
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
			Msg:  "请求参数格式错误",
		})
		return
	}
	in := user.RegisterInput{
		PhoneNumber: form.PhoneNumber,
		Username:    form.Username,
	}
	err = h.userUC.ValidateAndRegister(c.Request.Context(), in)
	if err != nil {
		switch {
		case errors.Is(err, userDM.ErrInvalidPhone):
			c.JSON(http.StatusBadRequest, Response{
				Code: 40001,
				Msg:  "请输入正确的手机号或验证码",
			})
		case errors.Is(err, userDM.ErrRegionNotOpen):
			c.JSON(http.StatusBadRequest, Response{
				Code: 40002,
				Msg:  "当前地区暂未开放服务，敬请期待",
			})
		case errors.Is(err, userDM.ErrInvalidVerifyCode):
			c.JSON(http.StatusBadRequest, Response{
				Code: 40003,
				Msg:  "验证码错误或已失效，请重新获取",
			})
		case errors.Is(err, userDM.ErrPhoneAlreadyRegistered):
			c.JSON(http.StatusConflict, Response{
				Code: 40901,
				Msg:  "该手机号已注册，请直接登录",
			})
		default:
			log.Printf("register failed: %v", err)
			c.JSON(http.StatusInternalServerError, Response{
				Code: 50000,
				Msg:  "系统繁忙，请稍后重试",
			})
		}
		return
	}
	c.JSON(http.StatusCreated, Response{
		Code: 0,
		Msg:  "注册成功",
	})
}
