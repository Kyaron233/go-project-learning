package api

// data用any
// 话说这个Msg是可空的对吧？Data呢？
type Response struct {
	Code int    `json:"code"`               // 非 0 表示失败 0 表示成功 这个它是业务的状态码 跟 HTTP 状态码不是同一个层次的东西
	Data any    `json:"data"`               // Data 就是数据咯
	Msg  string `json:"msg,omitempty:true"` // Msg是显示给前端（用户）看的
}
