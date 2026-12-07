package config

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/env"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

const envPrefix = "TIKTUK_"

// Config 应用顶层配置，与 config.yaml 结构一一对应。
type Config struct {
	App      AppConfig      `koanf:"app"`
	Database DatabaseConfig `koanf:"database"`
}

type AppConfig struct {
	Name string `koanf:"name"`
	Port int    `koanf:"port"`
}

type DatabaseConfig struct {
	Driver          string `koanf:"driver"`
	Host            string `koanf:"host"`
	Port            int    `koanf:"port"`
	User            string `koanf:"user"`
	Password        string `koanf:"password"`
	DBName          string `koanf:"dbname"`
	SSLMode         string `koanf:"sslmode"`
	TimeZone        string `koanf:"timezone"`
	MaxIdleConns    int    `koanf:"max_idle_conns"`
	MaxOpenConns    int    `koanf:"max_open_conns"`
	ConnMaxLifetime int    `koanf:"conn_max_lifetime"` // 单位：秒
}

// Load 从指定路径加载 YAML 配置，并叠加 TIKTUK_ 前缀的环境变量覆盖。
//
// 环境变量命名约定：使用双下划线 "__" 表示层级嵌套，单下划线 "_" 保留给字段名本身。
// 例如：
//   - TIKTUK_APP__PORT=9000                -> app.port
//   - TIKTUK_DATABASE__PASSWORD=secret     -> database.password
//   - TIKTUK_DATABASE__MAX_IDLE_CONNS=20   -> database.max_idle_conns
func Load(path string) (*Config, error) {
	k := koanf.New(".")

	if path == "" {
		p, ok := os.LookupEnv("TIKTUK_CONFIG")
		if !ok {
			return nil, errors.New("未指定合法的配置文件!") // 这里为什么lsp报错
		}
		path = p
	}
	// 1. 加载 YAML 配置文件
	if err := k.Load(file.Provider(path), yaml.Parser()); err != nil {
		return nil, fmt.Errorf("load config file %q: %w", path, err)
	}

	// 2. 叠加环境变量（高优先级覆盖 YAML）
	envProvider := env.Provider(envPrefix, ".", func(s string) string {
		s = strings.TrimPrefix(s, envPrefix)
		s = strings.ToLower(s)
		return strings.ReplaceAll(s, "__", ".")
	})
	if err := k.Load(envProvider, nil); err != nil {
		return nil, fmt.Errorf("load env config: %w", err)
	}

	// 3. 反序列化到结构体
	var cfg Config
	if err := k.Unmarshal("", &cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	// 4. 启动阶段 Fail-Fast 校验
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return &cfg, nil
}

// 下面的检验逻辑由gemini生成,跟当前节点的业务相关

// Validate 校验关键配置项的合法性，避免服务带着错误配置启动。
func (c *Config) Validate() error {
	if c.App.Port <= 0 || c.App.Port > 65535 {
		return fmt.Errorf("app.port must be between 1 and 65535, got %d", c.App.Port)
	}

	db := c.Database
	if db.Driver == "" {
		return errors.New("database.driver is required")
	}

	if db.Driver == "postgres" {
		if db.Host == "" {
			return errors.New("database.host is required for postgres")
		}
		if db.Port <= 0 || db.Port > 65535 {
			return fmt.Errorf("database.port must be between 1 and 65535, got %d", db.Port)
		}
		if db.User == "" {
			return errors.New("database.user is required for postgres")
		}
		if db.DBName == "" {
			return errors.New("database.dbname is required for postgres")
		}
	}

	if db.MaxIdleConns < 0 || db.MaxOpenConns < 0 || db.ConnMaxLifetime < 0 {
		return errors.New("database pool settings must be non-negative")
	}
	if db.MaxOpenConns > 0 && db.MaxIdleConns > db.MaxOpenConns {
		return fmt.Errorf("database.max_idle_conns (%d) cannot exceed max_open_conns (%d)", db.MaxIdleConns, db.MaxOpenConns)
	}

	return nil
}
