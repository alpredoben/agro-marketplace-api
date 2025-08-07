package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

type DatabaseConfig struct {
	Host            string        `mapstructure:"host"`
	Port            int           `mapstructure:"port"`
	Name            string        `mapstructure:"name"`
	Username        string        `mapstructure:"username"`
	Password        string        `mapstructure:"password"`
	SSLMode         string        `mapstructure:"ssl_mode"`
	Timezone        string        `mapstructure:"timezone"`
	MaxOpenConns    int           `mapstructure:"max_open_conns"`
	MaxIdleConns    int           `mapstructure:"max_idle_conns"`
	ConnMaxLifetime time.Duration `mapstructure:"conn_max_lifetime"`

	// Migration & Seed setting
	MigrationPath string `mapstructure:"migration_path"`
	SeedPath      string `mapstructure:"seed_path"`

	// Connection retry settings
	MaxRetries    int           `mapstructure:"max_retries"`
	RetryInterval time.Duration `mapstructure:"retry_interval"`

	// Query settings
	QueryTimeout time.Duration `mapstructure:"query_timeout"`

	// Logging
	LogQueries bool `mapstructure:"log_queries"`
	LogLevel   int  `mapstructure:"log_level"`
}

func LoadDatabaseConfig() {
	viper.BindEnv("database.host", "DB_HOST")
	viper.BindEnv("database.host", "DB_HOST")
	viper.BindEnv("database.port", "DB_PORT")
	viper.BindEnv("database.name", "DB_NAME")
	viper.BindEnv("database.username", "DB_USERNAME")
	viper.BindEnv("database.password", "DB_PASSWORD")
	viper.BindEnv("database.ssl_mode", "DB_SSL_MODE")
	viper.BindEnv("database.timezone", "DB_TIMEZONE")
	viper.BindEnv("database.max_open_conns", "DB_MAX_OPEN_CONNS")
	viper.BindEnv("database.max_idle_conns", "DB_MAX_IDLE_CONNS")
	viper.BindEnv("database.conn_max_lifetime", "DB_CONN_MAX_LIFETIME")
	viper.BindEnv("database.migration_path", "DB_MIGRATION_PATH")
	viper.BindEnv("database.seed_path", "DB_SEED_PATH")
	viper.BindEnv("database.max_retries", "DB_MAX_RETRIES")
	viper.BindEnv("database.retry_interval", "DB_RETRY_INTERVAL")
	viper.BindEnv("database.query_timeout", "DB_QUERY_TIMEOUT")
	viper.BindEnv("database.log_queries", "DB_LOG_QUERIES")
	viper.BindEnv("database.log_level", "DB_LOG_LEVEL")
}

func SetDatabaseDefaults() {
	// Database defaults
	viper.SetDefault("database.host", "localhost")
	viper.SetDefault("database.port", 5432)
	viper.SetDefault("database.ssl_mode", "disable")
	viper.SetDefault("database.timezone", "Asia/Jakarta")
	viper.SetDefault("database.max_open_conns", 25)
	viper.SetDefault("database.max_idle_conns", 25)
	viper.SetDefault("database.conn_max_lifetime", "5m")
	viper.SetDefault("database.migration_path", "./internal/database/migrations")
	viper.SetDefault("database.seed_path", "./internal/database/seeds")
	viper.SetDefault("database.max_retries", 3)
	viper.SetDefault("database.retry_interval", "5s")
	viper.SetDefault("database.query_timeout", "30s")
	viper.SetDefault("database.log_queries", true)
	viper.SetDefault("database.log_level", 1)
}

func (d *DatabaseConfig) GetDbUrl() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s TimeZone=%s", d.Host, d.Port, d.Username, d.Password, d.Name, d.SSLMode, d.Timezone)
}
