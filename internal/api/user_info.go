package api

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	userDM "tiktuk/internal/domain/user"

	"github.com/gin-gonic/gin"
)

type userinfoDto struct {
	ID string `form:"id" json:"id" binding:"required"`
}

func (h *UserHandler) getUserInfo(c *gin.Context) {
	var form userinfoDto
	if err := c.ShouldBind(&form); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code: 40000,
			Msg:  "请求参数格式错误",
		})
		return
	}

	id, err := strconv.ParseUint(form.ID, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code: 40000,
			Msg:  "用户 ID 格式错误",
		})
		return
	}

	data, err := h.userUC.GetMaskedInfo(c.Request.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, userDM.ErrUserNotFound):
			c.JSON(http.StatusNotFound, Response{
				Code: 40401,
				Msg:  "用户不存在",
			})
		default:
			log.Printf("get user info failed (id=%d): %v", id, err)
			c.JSON(http.StatusInternalServerError, Response{
				Code: 50000,
				Msg:  "系统繁忙，请稍后重试",
			})
		}
		return
	}

	c.JSON(http.StatusOK, Response{
		Code: 0,
		Data: data,
		Msg:  "",
	})
}
