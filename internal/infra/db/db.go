package db

import (
	"context"

	"tiktuk/internal/config"

	"gorm.io/gorm"
)

func NewGormDB(ctx context.Context, cfg config.DatabaseConfig) (*gorm.DB, func() error, error) {
	if cfg.Driver == "postgres" {
		return newPostgres(ctx, cfg)
	}
	return newPostgres(ctx, cfg)
}
