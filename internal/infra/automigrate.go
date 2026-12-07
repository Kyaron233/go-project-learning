package infra

import (
	"fmt"

	userInfra "tiktuk/internal/infra/user"

	"gorm.io/gorm"
)

type migrator struct {
	name string
	fn   func(*gorm.DB) error
}

// Migrate 统一执行所有 infra 模块的表结构自动迁移（仅适用于开发/初始化阶段）。
func Migrate(db *gorm.DB) error {
	if db == nil {
		return fmt.Errorf("infra.Migrate: db is nil")
	}

	migrators := []migrator{
		{name: "user", fn: userInfra.Migrate},
	}

	for _, m := range migrators {
		if err := m.fn(db); err != nil {
			return fmt.Errorf("migrate %s: %w", m.name, err)
		}
	}
	return nil
}
