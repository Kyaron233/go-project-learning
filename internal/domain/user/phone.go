package user

import "strings"

// Carrier 手机号运营商
type Carrier string

const (
	Mobile  Carrier = "mobile"  // 移动
	Unicom  Carrier = "unicom"  // 联通
	Telecom Carrier = "telecom" // 电信
	Other   Carrier = "other"   // 其他 (这样写应该也可以吧....)
)

// 暂时先写成 Other 不合法吧
// Valid 校验运营商取值是否合法
func (c Carrier) Valid() bool {
	switch c {
	case Mobile, Unicom, Telecom:
		return true
	default:
		return false
	}
}

// Region 手机号所属地区
type Region string

const (
	Mainland Region = "mainland" // 中国大陆
	HongKong Region = "hongkong" // 中国香港
	Overseas Region = "overseas" // 境外
)

type Phone struct {
	Region  Region
	Number  string
	Carrier Carrier
}

// 陷阱!我记得之前看过 Golang 的字符串好像直接调用 len 计数会有问题?还是只针对中文场景来着,先写着,一会看看吧
func validatePhoneNumber(number) (Phone, error) {
	if len(number) == 11 {
		if strings.HasPrefix(number, "1") {
			// TODO:LLM:上面还有一层,你判断一下运营商,出于简单:前缀是 139 的为移动卡,132 的为联通卡,其他为电信卡,你写一个不导出的工具函数完成一下
			return &Phone{
				Region:  Mainland,
				Number:  number,
				Carrier: c,
			}, nil
		}
	}
	// TODO:LLM:帮我把香港的也补充一下,香港的逻辑你自己上网搜.只需要返回大陆和香港的就行,海外的目前不需要返回.注意报错信息,这个函数上面的逻辑也是一样可能会有报错,你处理一下
}

func NewPhone(number string) (Phone, error) {
	// 这里我们假设validatePhoneNumber调用一个RPC函数,根据号码来判断运营商,归属地等信息
	// 错误类型也在user包中定义

	// 我们不应该在构造函数里面塞 RPC! 首先这样不符合依赖倒置,其次这样太重了
	// 注意对象构建完毕了不代表注册逻辑完成了!
	//
	if p, err := validatePhoneNumber(number); err != nil {
		return nil, err
	} else {
		return p, nil
	}
}
