package user

import "errors"

var (
	// ErrInvalidPhone 手机号格式、位数或区号不合法。
	ErrInvalidPhone = errors.New("手机号格式不合法")
	// ErrRegionNotOpen 当前号码所属地区暂未开放注册。
	ErrRegionNotOpen = errors.New("当前地区暂未开放注册")
	// ErrInvalidVerifyCode 验证码格式有误、不匹配或已过期。
	ErrInvalidVerifyCode = errors.New("验证码错误或已过期")
	// ErrPhoneAlreadyRegistered 该手机号已注册（查重或唯一索引冲突）。
	ErrPhoneAlreadyRegistered = errors.New("该手机号已注册")
<<<<<<< HEAD
	// ErrUserRegisterBanned 用户命中风控封禁或未知风险等级，禁止注册。
	ErrUserRegisterBanned = errors.New("此用户被禁止注册")
	// ErrUserMissingInfo 用户注册表单缺失信息
	ErrUserMissingInfo = errors.New("缺失注册信息!")
=======
	// ErrUserNotFound 指定用户不存在。
	ErrUserNotFound = errors.New("用户不存在")
	// ErrCorruptedPhone 持久化存储中的手机号数据异常（归属地或号码格式不合法）。
	ErrCorruptedPhone = errors.New("手机号数据异常")
>>>>>>> refs/remotes/origin/main
)
