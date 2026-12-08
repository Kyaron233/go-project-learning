package user

import (
	"context"
)

type Repo interface {
	Save(ctx context.Context, u *User) error
	// Deactivate(ctx context,)
	// Gemini 说 Repo 里面不该有Deactivate? 因为 Deactivate 他是一个业务操作
	// 同样的,这个 Save 方法他也应该是接受一个 User 对象,然后在 User 这个 domain 里面进行组装
	//
	FindByID(ctx context.Context, id uint64) (*User, error)
}
