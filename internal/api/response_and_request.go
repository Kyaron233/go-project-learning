package api

import "tiktuk/internal/domain/user"

type RegisterForm struct {
	PhoneNumber user.Phone
	Username    string
}

// 用俩 any 是好的写法吗?先看看吧
type ApiResponse struct {
	Code int
	Data any // Data 理论上来说应该跟 error 是互斥的,也就是他们不会同时有值.
	Err  any
}
