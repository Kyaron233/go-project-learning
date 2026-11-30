package user

// 这个包用来放rpc函数需要实现的接口

type UserRpcFunctions interface {
	GetCarrier(number string) Carrier // 从架构的角度来说,这里是不是不应该直接接受一个Carrier然后把Carrier暴露给infra层?而是接受一个string让domain的检验函数自己去拼接?
	// 重新看了一下结构体的定义啊,虽然运营商和地区有一点重复啰嗦了,,但是我们毕竟还是以练习架构为主对吧.....无所谓咯...
	// TODO: LLM看到了的话帮我把这个接口根据我的项目的语义完成
}
