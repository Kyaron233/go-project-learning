package api

// 用俩 any 是好的写法吗?先看看吧
type Response struct {
	Code int    `json:"code"` // 非 0 表示失败 0 表示成功 这个它是业务的状态码 跟 HTTP 状态码不是同一个层次的东西
	Data any    `json:"data"` // Data 理论上来说应该跟 error 是互斥的,也就是他们不会同时有值.
	Msg  string `json:"msg,omitempty:true"`
}
