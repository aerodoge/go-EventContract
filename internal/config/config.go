package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Server struct {
		Port    int           `mapstructure:"port"`
		Timeout time.Duration `mapstructure:"timeout"`
	}

	Database struct {
		DSN     string `mapstructure:"dsn"`
		MaxIdle int    `mapstructure:"max_idle"`
		MaxOpen int    `mapstructure:"max_open"`
	}

	Redis struct {
		Addr     string `mapstructure:"addr"`
		Password string `mapstructure:"password"`
		DB       int    `mapstructure:"db"`
	}

	JWT struct {
		SecretKey     string        `mapstructure:"secret_key"`
		TokenDuration time.Duration `mapstructure:"token_duration"`
	}

	Blockchain struct {
		Endpoint   string `mapstructure:"endpoint"`
		Contract   string `mapstructure:"contract"`
		PrivateKey string `mapstructure:"private_key"`
	}

	Reward struct {
		LevelDifferences map[int]float64 `mapstructure:"level_differences"`
		LevelThresholds  map[int]int64   `mapstructure:"level_thresholds"`
		CommissionRates  map[int]float64 `mapstructure:"commission_rates"`
	}

	PriceEngine struct {
		BinanceBaseURL  string   `mapstructure:"binance_base_url"`
		TiingoAPIToken  string   `mapstructure:"tiingo_api_token"`
		TiingoSymbols   []string `mapstructure:"tiingo_symbols"`
		CacheMaxAgeSec  float64  `mapstructure:"cache_max_age_sec"`
		AIServiceURL    string   `mapstructure:"ai_service_url"`
	} `mapstructure:"price_engine"`

	Migration struct {
		Dir string `mapstructure:"migration_dir"`
	}

	Logging struct {
		Level  string `mapstructure:"level"`
		File   string `mapstructure:"file"`
		Format string `mapstructure:"format"`
	}
}

func LoadConfig(path string) (*Config, error) {
	viper.SetConfigFile(path)
	viper.SetConfigType("yaml")

	// 设置默认值
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("server.timeout", "30s")
	viper.SetDefault("database.max_idle", 10)
	viper.SetDefault("database.max_open", 100)
	viper.SetDefault("redis.db", 0)
	viper.SetDefault("jwt.token_duration", "24h")
	viper.SetDefault("logging.level", "info")
	viper.SetDefault("price_engine.binance_base_url", "https://fapi.binance.com")
	viper.SetDefault("price_engine.cache_max_age_sec", 2.0)
	viper.SetDefault("price_engine.tiingo_symbols", []string{
		"xauusd", "xagusd", "copperusd", "oilusd",
		"eurusd", "gbpusd", "audusd", "nzdusd", "usdjpy", "usdcad",
	})

	// 读取环境变量
	viper.AutomaticEnv()

	// 读取配置文件
	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file: %v", err)
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %v", err)
	}

	// 验证必需配置
	if cfg.Server.Port == 0 {
		return nil, fmt.Errorf("server port is required")
	}

	if cfg.Database.DSN == "" {
		return nil, fmt.Errorf("database DSN is required")
	}

	if cfg.Redis.Addr == "" {
		return nil, fmt.Errorf("redis address is required")
	}

	if cfg.JWT.SecretKey == "" {
		return nil, fmt.Errorf("jwt secret key is required")
	}

	return &cfg, nil
}

func (c *Config) Validate() error {
	// 验证配置值
	if c.Server.Port <= 0 || c.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d", c.Server.Port)
	}

	if c.Database.MaxIdle < 0 {
		return fmt.Errorf("invalid database max idle connections: %d", c.Database.MaxIdle)
	}

	if c.Database.MaxOpen <= 0 {
		return fmt.Errorf("invalid database max open connections: %d", c.Database.MaxOpen)

	}

	return nil
}

func (c *Config) GetDatabaseURL() string {
	return c.Database.DSN
}

func (c *Config) GetRedisURL() string {
	return fmt.Sprintf("%s:%d", c.Redis.Addr, c.Redis.DB)
}
