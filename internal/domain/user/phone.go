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

// 陷阱提示：Go 的 len(s) 统计的是字节数而不是字符数（遇到中文等多字节字符会不准）。
// 这里先用 isAllDigits 校验每个字节都是 ASCII 数字 '0'..'9'，此时 len(s) 就严格等于数字位数。
func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// detectMainlandCarrier 简化版号段识别：139 移动、132 联通、其余电信。
func detectMainlandCarrier(number string) Carrier {
	switch {
	case strings.HasPrefix(number, "139"):
		return Mobile
	case strings.HasPrefix(number, "132"):
		return Unicom
	default:
		return Telecom
	}
}

func isHongKongMobile(local string) bool {
	if len(local) != 8 || !isAllDigits(local) {
		return false
	}
	// 根据香港通讯事务管理局(OFCA)规则，香港本地手机号为 8 位数字，首位为 4/5/6/7/8/9。
	switch local[0] {
	case '4', '5', '6', '7', '8', '9':
		return true
	default:
		return false
	}
}

func validatePhoneNumber(number string) (Phone, error) {
	raw := strings.TrimSpace(number)

	// 中国大陆：11 位纯数字且以 1 开头（支持带 +86 前缀）
	mainland := strings.TrimPrefix(raw, "+86")
	if len(mainland) == 11 && isAllDigits(mainland) && strings.HasPrefix(mainland, "1") {
		return Phone{
			Region:  Mainland,
			Number:  mainland,
			Carrier: detectMainlandCarrier(mainland),
		}, nil
	}

	// 中国香港：8 位纯数字，首位为 4/5/6/7/8/9（支持带 +852 或 852 前缀）
	hk := strings.TrimPrefix(raw, "+852")
	if hk == raw {
		hk = strings.TrimPrefix(raw, "852")
	}
	if isHongKongMobile(hk) {
		return Phone{
			Region:  HongKong,
			Number:  hk,
			Carrier: Other,
		}, nil
	}

	return Phone{}, ErrInvalidPhone
}

func NewPhone(number string) (Phone, error) {
	// 这里我们假设validatePhoneNumber调用一个RPC函数,根据号码来判断运营商,归属地等信息
	// 错误类型也在user包中定义

	// 我们不应该在构造函数里面塞 RPC! 首先这样不符合依赖倒置,其次这样太重了
	// 注意对象构建完毕了不代表注册逻辑完成了!
	p, err := validatePhoneNumber(number)
	if err != nil {
		return Phone{}, err
	}
	return p, nil
}

// Masked 校验手机号归属与格式合法性，并按地区规则返回脱敏后的号码。
// 若库中读出的手机号为脏数据，返回 ErrCorruptedPhone。
func (p Phone) Masked() (string, error) {
	switch p.Region {
	case Mainland:
		if len(p.Number) != 11 || !isAllDigits(p.Number) || p.Number[0] != '1' || p.Number[1] < '3' || p.Number[1] > '9' {
			return "", ErrCorruptedPhone
		}
		return p.Number[:3] + "****" + p.Number[7:], nil
	case HongKong:
		if !isHongKongMobile(p.Number) {
			return "", ErrCorruptedPhone
		}
		return p.Number[:2] + "****" + p.Number[6:], nil
	default:
		return "", ErrCorruptedPhone
	}
}
