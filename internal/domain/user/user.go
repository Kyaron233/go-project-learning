package user

import "fmt"


type User struct {
	Phone    Phone
	Username string
	Status   Status
}

func newUser(p Phone,name string,s Status) (*User) {
	return *User{
		Phone: p,
		Username: name,
		Status:s,
	}
}


// carrierResolver 解析号码归属的运营商。
// TODO :后续由虚拟 RPC 服务提供真实实现；返回零值 Carrier("") 表示无法判断。
type carrierResolver func(number string) Carrier

// defaultCarrierResolver 占位实现：号段服务接入前一律判为中国移动。
func defaultCarrierResolver(string) Carrier { return Mobile }

// riskCheck 根据号码归属推导账号初始安全等级：
// 境内三大运营商 -> Safe；境外号码 -> Abroad；无法判断 -> Risky。
func (p *Phone) riskCheck(resolve carrierResolver) Safety {
	if resolve == nil {
		resolve = defaultCarrierResolver
	}

	switch resolve(p.Number) {
	case Mobile, Unicom, Telecom:
		return Safe
	case Overseas:
		return Abroad
	default:
		return Risky
	}
}

func Register(p Phone,name string) (error){
	if p.Carrier == Unicom{
		return fmt.Errorf("联通不准用!!(这里只是个示例没有歧视联通的意思..)")
	}

	
	status := newStatusWithOptions()
	u := newUser(p,name,status)
	
	return nil

}



func (u *User) 
