package user

type Status struct {
	Banned       bool
	AllowPublish bool
	AllowComment bool
	AllowIM      bool
}

// StatusOption 按需覆盖 Status 的某一项。
type StatusOption func(*Status)

// DefaultNormalStatus 正常注册用户的默认状态：未封禁，发布/评论/私信全部放开。
func DefaultNormalStatus() Status {
	return newStatusWithOptions()
}

// DefaultRestrictStatus 受限用户的默认状态：未封禁，但限制发布、评论与私信（仅允许浏览）。
func DefaultRestrictStatus() Status {
	return newStatusWithOptions(
		WithAllowPublish(false),
		WithAllowComment(false),
		WithAllowIM(false),
	)
}

// DefaultBannedStatus 封禁状态：已封禁且关闭所有交互权限。
func DefaultBannedStatus() Status {
	return newStatusWithOptions(
		WithBanned(true),
		WithAllowPublish(false),
		WithAllowComment(false),
		WithAllowIM(false),
	)
}

// defaultStatus 新注册用户的默认状态：等级正常、未封禁、各项权限放开。
func defaultStatus() Status {
	return Status{
		Banned:       false,
		AllowPublish: true,
		AllowComment: true,
		AllowIM:      true,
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
