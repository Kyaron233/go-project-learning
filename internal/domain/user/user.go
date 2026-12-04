package user

import (
	"context"
)

type User struct {
	Phone    Phone
	Username string
	Status   Status
}

func newUser(p Phone, name string, s Status) (*User, error) {
	if p == (Phone{}) || name == "" {
		return nil, ErrUserMissingInfo
	}
	if s.Banned {
		return nil, ErrUserRegisterBanned
	}

	return &User{
		Phone:    p,
		Username: name,
		Status:   s,
	}, nil
}

type carrierResolver func(number string) Carrier

// defaultCarrierResolver 占位实现：号段服务接入前一律判为中国移动。
// 晚点也放进 infra 里面
func defaultCarrierResolver(string) Carrier { return Mobile }

// 把风控和地区等信息放一起了,还有昵称风控
type RegInfoReq struct {
	Number   string
	AreaCode string
	Username string
}

type RiskLevel string

const (
	Safe     RiskLevel = "safe"
	Restrict RiskLevel = "restrict"
	Banned   RiskLevel = "banned"
)

// GetStatus 根据风险等级返回对应的初始用户状态；未知等级默认按封禁兜底（fail-closed）。
func (r RiskLevel) GetStatus() Status {
	switch r {
	case Safe:
		return DefaultNormalStatus()
	case Restrict:
		return DefaultRestrictStatus()
	case Banned:
		return DefaultBannedStatus()
	default:
		return DefaultBannedStatus()
	}
}

type CheckedRegInfo struct {
	Phone    Phone
	Username string
	RiskLevel
}

type RegInfoChecker interface {
	RegisterRiskCheck(ctx context.Context, req RegInfoChecker)
}

func (p *Phone) riskCheck() Status {
	return newStatusWithOptions()
}

func Register(res CheckedRegInfo) (*User, error) {
	return newUser(res.Phone, res.Username, res.RiskLevel.GetStatus())
	// QUESTION: 这里我想做的是根据 RiskLevel 来获取 Status 嘛,但是我不知道该如何组织这个代码
	// 具体来说:如果我把他放进 Status 包,但是这个 Status 本来是应该不认识 RiskLevel 的,这样会很丑吧
	// 如果放进 RiskLevel 包,那么到时候 Status 改字段了那还得回来改这个
}
