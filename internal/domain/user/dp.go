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

// Safety 账号安全等级
type Safety string

const (
	Safe   Safety = "safe"   // 正常
	Abroad Safety = "abroad" // 海外/异地登录等风险场景
	Risky  Safety = "risky"  // 高风险
)

// Valid 校验安全等级取值是否合法
func (s Safety) Valid() bool {
	switch s {
	case Safe, Abroad, Risky:
		return true
	default:
		return false
	}
}

type Status struct {
	SafetyLevel  Safety
	Banned       bool
	AllowPublish bool
	AllowComment bool
	AllowIM      bool
}

// StatusOption 按需覆盖 Status 的某一项。
type StatusOption func(*Status)

// defaultStatus 新注册用户的默认状态：等级正常、未封禁、各项权限放开。
func defaultStatus() Status {
	return Status{
		SafetyLevel:  Safe,
		Banned:       false,
		AllowPublish: true,
		AllowComment: true,
		AllowIM:      true,
	}
}

// WithSafetyLevel 指定安全等级；非法值会被忽略，保留默认等级。
func WithSafetyLevel(l Safety) StatusOption {
	return func(s *Status) {
		if l.Valid() {
			s.SafetyLevel = l
		}
	}
}

// WithBanned 指定封禁状态。
func WithBanned(b bool) StatusOption {
	return func(s *Status) { s.Banned = b }
}

// WithAllowPublish 指定发布权限。
func WithAllowPublish(b bool) StatusOption {
	return func(s *Status) { s.AllowPublish = b }
}

// WithAllowComment 指定评论权限。
func WithAllowComment(b bool) StatusOption {
	return func(s *Status) { s.AllowComment = b }
}

// WithAllowIM 指定私信权限。
func WithAllowIM(b bool) StatusOption {
	return func(s *Status) { s.AllowIM = b }
}

// newStatusWithOptions 返回默认状态，并按顺序应用 opts 覆盖指定字段。
func newStatusWithOptions(opts ...StatusOption) Status {
	s := defaultStatus()
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		opt(&s)
	}
	return s
}
