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

func isASCIIDigits(s string) bool {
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

// isValidHKMobile 校验香港本地 8 位手机号码（OFCA 规划：首位为 4/5/6/7/8/9）。
func isValidHKMobile(number string) bool {
	if len(number) != 8 || !isASCIIDigits(number) {
		return false
	}
	switch number[0] {
	case '4', '5', '6', '7', '8', '9':
		return true
	default:
		return false
	}
}

// 陷阱!我记得之前看过 Golang 的字符串好像直接调用 len 计数会有问题?还是只针对中文场景来着,先写着,一会看看吧
// (注：len 统计字节数；先用 isASCIIDigits 保证全为 ASCII 数字后，len 即等于字符数)
func validatePhoneNumber(number string) (Phone, error) {
	if len(number) == 11 && isASCIIDigits(number) && strings.HasPrefix(number, "1") {
		return Phone{
			Region:  Mainland,
			Number:  number,
			Carrier: detectMainlandCarrier(number),
		}, nil
	}

	hkNum := strings.TrimPrefix(number, "+852")
	if hkNum == number {
		hkNum = strings.TrimPrefix(number, "852")
	}
	if isValidHKMobile(hkNum) {
		return Phone{
			Region:  HongKong,
			Number:  hkNum,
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
