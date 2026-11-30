package user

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

func validatePhoneNumber(number) {
	//
}

func NewPhone(number string) (Phone, error) {
	// 这里我们假设validatePhoneNumber调用一个RPC函数,根据号码来判断运营商,归属地等信息
	// 并且错误类型也在user包中定义

	if p, err := validatePhoneNumber(number); err != nil {
		return nil, err
	} else {
		return p, nil
	}
}
