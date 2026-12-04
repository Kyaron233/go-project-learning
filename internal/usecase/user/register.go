package user

import (
	userDM "tiktuk/internal/domain/user"
)

type UserUC struct {
	// 持有抽象接口就行,具体实现交给infra
	repo    userDM.Repo
	checker userDM.RegInfoChecker
}

func NewUserUC(repo userDM.Repo, checker userDM.RegInfoChecker) *UserUC {
	return &UserUC{
		repo:    repo,
		checker: checker,
	}
}

// 我在这里讲讲我的构建的想法吧

// 这个函数接收来自 API 层的参数（当然这个参数列表我还没填哈）
// 额 不应该用列表() 而是定义一个请求结构体
// 而且不能直接从 api 层导入,不然就循环了....

// TODO: 你帮我定义一下请求字段 UserRegCmd 包含手机号(string 而不是 Phone),用户名,
func VaildateAndCreate() (*userDM.User, error) {
}

// 但是有一点我没有想明白哈，我为什么要把这个用户的引用发给他呢？因为我把这个用户的引用发给他之后，他才能够根据这个用户的引用，传递参数给别的函数嘛，比如我们当前 use case 的函数

// 但是我发现有一个问题，他这样会触发依赖穿透。他本来是不应该拿着这个穿透的，导致我们现在的架构就很乱。
// 同时，我觉得 API 层是否可以持有我们当前 use case 层的这个对象呢？

// -- 下面是思路2

// 我这里写成 interface，是想着把它用在当前包里面，再写一个 use case impl 之类的，有点类似 Java 那种感觉。这样的好处是解耦性很强，一会儿讨论一下吧
type userUC interface {
	VaildateAndCreate() error // 既然调用层已经持有这个 use case 的引用了，那么就没有必要把用户对象发送给它了，它直接拿这个 use case 就行了
	// 那这么说来，这个 use case 用结构体会不会更好？用结构体，然后可能它绑定一个当时正在处理的对象，你觉得这样会不会更好？
}

// 这里假设userUC不是interface而是一个结构体
func (u *userUC) VaildateAndCreate() error {
}
