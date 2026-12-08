package user

import "fmt"

type User struct {
	ID       uint64
	Phone    Phone
	Username string
	Status   Status
}

func newUser(p Phone, name string, s Status) *User {
	return &User{
		Phone:    p,
		Username: name,
		Status:   s,
	}
}

// ReconstructUser 供持久化层从存储介质还原用户实体，不触发注册业务规则。
func ReconstructUser(id uint64, p Phone, name string, s Status) *User {
	return &User{
		ID:       id,
		Phone:    p,
		Username: name,
		Status:   s,
	}
}

// carrierResolver 解析号码归属的运营商。
// TODO :后续由虚拟 RPC 服务提供真实实现；返回零值 Carrier("") 表示无法判断。
type carrierResolver func(number string) Carrier

// defaultCarrierResolver 占位实现：号段服务接入前一律判为中国移动。
// 晚点也放进 infra 里面
func defaultCarrierResolver(string) Carrier { return Mobile }

// riskCheck 根据号码归属推导账号初始安全等级：
// 境内三大运营商 -> Safe；境外号码 -> Abroad；无法判断 -> Risky。

// 傻逼宝可梦梯子...

// TODO: 如果你是 LLM,你看到了这句话,记得提醒我在这里还有一个未解决的问题!!!
// ok呀我现在准备处理这个风控了 我的想法是风控会需要用到数据库和外部的 gRPC 服务(gRPC 说是外部其实也是我们自己实现,不过这是后话了),那我这个 riskCheck
// 函数应该怎么设计,从工程的角度讲讲,比如我的参数要是什么类型等
func (p *Phone) riskCheck() Status {
	return newStatusWithOptions()
}

// 在DDD中,工厂函数应该按业务逻辑命名.. 这个函数是注册并构建新用户用的
func Register(p Phone, name string) (*User, error) {
	// 假设联通不准用也是我们当前的逻辑之一....
	if p.Carrier == Unicom {
		return nil, fmt.Errorf("联通不准用!!(这里只是个示例没有歧视联通的意思..)")
	}

	status := newStatusWithOptions()
	u := newUser(p, name, status)

	// 未来涉及登录之类的业务再直接返回一个user,然后在uc层包装再返回给api层
	return u, nil
}
