package db

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"time"

	"tiktuk/internal/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// NewPostgres 初始化 Postgres 数据库连接，第二个返回值是关闭底层连接池的清理函数。
func NewPostgres(ctx context.Context, cfg config.DatabaseConfig) (*gorm.DB, func() error, error) {
	sslmode := cfg.SSLMode
	if sslmode == "" {
		sslmode = "disable"
	}

	timezone := cfg.TimeZone
	if timezone == "" {
		timezone = "Asia/Shanghai"
	}
	q := url.Values{}
	q.Set("sslmode", sslmode)
	q.Set("TimeZone", timezone)

	u := &url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(cfg.User, cfg.Password),
		Host:     net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)),
		Path:     "/" + cfg.DBName,
		RawQuery: q.Encode(),
	}
	dsn := u.String()

	// 修改：移除手动 sql.Open("pgx", ...) 和缺少前缀的 _ "pgx/v5/stdlib" 导入，
	// 也修正了之前 postgres.Open(postgres.New(...)) 多包一层 dialector 的问题。
	// 直接由 gorm.Open(postgres.Open(dsn), ...) 统一管理底层 pgx 连接池，
	// 同时开启 TranslateError 将 Postgres 唯一键冲突等错误自动翻译为 gorm.ErrDuplicatedKey。
	gormDB, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		TranslateError: true,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("open postgres: %w", err)
	}

	// 修改：通过 gormDB.DB() 取出 GORM 底层持有的 *sql.DB，保证连接池配置、探活、关闭操作的是同一个连接池
	sqlDB, err := gormDB.DB()
	if err != nil {
		return nil, nil, fmt.Errorf("get underlying sql.DB: %w", err)
	}

	// 补齐：配置连接池参数（config.yaml 中 conn_max_lifetime 单位为秒）
	if cfg.MaxIdleConns > 0 {
		sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	}
	if cfg.MaxOpenConns > 0 {
		sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	}
	if cfg.ConnMaxLifetime > 0 {
		sqlDB.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetime) * time.Second)
	}

	// 补齐：带超时的启动探活（Fail-Fast），避免配置填错或数据库不可达时服务“假启动”
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := sqlDB.PingContext(pingCtx); err != nil {
		// 探活失败时关闭已创建的连接池，防止资源泄漏
		_ = sqlDB.Close()
		return nil, nil, fmt.Errorf("ping postgres: %w", err)
	}

	// 修改：直接返回 sqlDB.Close 方法值（签名本身即为 func() error），更简洁
	return gormDB, sqlDB.Close, nil
}
