package config

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config holds all configuration for our application
type Config struct {
	App      AppConfig      `mapstructure:"app"`
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	Redis    RedisConfig    `mapstructure:"redis"`
	RabbitMQ RabbitMQConfig `mapstructure:"rabbitmq"`
	JWT      JWTConfig      `mapstructure:"jwt"`
	Password PasswordConfig `mapstructure:"password"`
	// MinIO      MinIOConfig      `mapstructure:"minio"`
	// SMTP       SMTPConfig       `mapstructure:"smtp"`
	RateLimit  RateLimitConfig  `mapstructure:"rate_limit"`
	Locale     LocaleConfig     `mapstructure:"locale"`
	Log        LogConfig        `mapstructure:"log"`
	Monitoring MonitoringConfig `mapstructure:"monitoring"`
	CORS       CORSConfig       `mapstructure:"cors"`
	Security   SecurityConfig   `mapstructure:"security"`
	Upload     UploadConfig     `mapstructure:"upload"`
	Pagination PaginationConfig `mapstructure:"pagination"`
	Captcha    CaptchaConfig    `mapstructure:"captcha"`
	PDF        PDFConfig        `mapstructure:"pdf"`
	Excel      ExcelConfig      `mapstructure:"excel"`
	Cache      CacheConfig      `mapstructure:"cache"`
	API        APIConfig        `mapstructure:"api"`
	Worker     WorkerConfig     `mapstructure:"worker"`
	Health     HealthConfig     `mapstructure:"health"`
	External   ExternalConfig   `mapstructure:"external"`
	Test       TestConfig       `mapstructure:"test"`
}

// AppConfig holds application-level configuration
type AppConfig struct {
	Name     string `mapstructure:"name"`
	Env      string `mapstructure:"env"`
	Debug    bool   `mapstructure:"debug"`
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	URL      string `mapstructure:"url"`
	Version  string `mapstructure:"version"`
	Timezone string `mapstructure:"timezone"`
}

// ServerConfig holds HTTP server configuration
type ServerConfig struct {
	ReadTimeout     time.Duration `mapstructure:"read_timeout"`
	WriteTimeout    time.Duration `mapstructure:"write_timeout"`
	IdleTimeout     time.Duration `mapstructure:"idle_timeout"`
	ShutdownTimeout time.Duration `mapstructure:"shutdown_timeout"`
}

// RateLimitConfig holds rate limiting configuration
type RateLimitConfig struct {
	RequestsPerMinute int           `mapstructure:"requests_per_minute"`
	BurstSize         int           `mapstructure:"burst_size"`
	CleanupInterval   time.Duration `mapstructure:"cleanup_interval"`
}

// LocaleConfig holds localization configuration
type LocaleConfig struct {
	DefaultLanguage    string   `mapstructure:"default_language"`
	SupportedLanguages []string `mapstructure:"supported_languages"`
	LocalePath         string   `mapstructure:"locale_path"`
}

// LogConfig holds logging configuration
type LogConfig struct {
	Level      string `mapstructure:"level"`
	Format     string `mapstructure:"format"`
	Output     string `mapstructure:"output"`
	FilePath   string `mapstructure:"file_path"`
	MaxSize    string `mapstructure:"max_size"`
	MaxBackups int    `mapstructure:"max_backups"`
	MaxAge     int    `mapstructure:"max_age"`
	Compress   bool   `mapstructure:"compress"`
}

// MonitoringConfig holds monitoring configuration
type MonitoringConfig struct {
	PrometheusEnabled bool   `mapstructure:"prometheus_enabled"`
	PrometheusPort    int    `mapstructure:"prometheus_port"`
	PrometheusPath    string `mapstructure:"prometheus_path"`
	GrafanaEnabled    bool   `mapstructure:"grafana_enabled"`
	GrafanaPort       int    `mapstructure:"grafana_port"`
	GrafanaAdminUser  string `mapstructure:"grafana_admin_user"`
	GrafanaAdminPass  string `mapstructure:"grafana_admin_password"`
}

// CORSConfig holds CORS configuration
type CORSConfig struct {
	AllowedOrigins   []string `mapstructure:"allowed_origins"`
	AllowedMethods   []string `mapstructure:"allowed_methods"`
	AllowedHeaders   []string `mapstructure:"allowed_headers"`
	ExposedHeaders   []string `mapstructure:"exposed_headers"`
	AllowCredentials bool     `mapstructure:"allow_credentials"`
	MaxAge           int      `mapstructure:"max_age"`
}

// SecurityConfig holds security headers configuration
type SecurityConfig struct {
	ContentTypeNoSniff    bool `mapstructure:"content_type_nosniff"`
	FrameDeny             bool `mapstructure:"frame_deny"`
	XSSProtection         bool `mapstructure:"xss_protection"`
	HSTSMaxAge            int  `mapstructure:"hsts_max_age"`
	HSTSIncludeSubdomains bool `mapstructure:"hsts_include_subdomains"`
	HSTSPreload           bool `mapstructure:"hsts_preload"`
}

// UploadConfig holds file upload configuration
type UploadConfig struct {
	MaxSize          string   `mapstructure:"max_size"`
	AllowedFileTypes []string `mapstructure:"allowed_file_types"`
	UploadPath       string   `mapstructure:"upload_path"`
}

// PaginationConfig holds pagination configuration
type PaginationConfig struct {
	DefaultPageSize int `mapstructure:"default_page_size"`
	MaxPageSize     int `mapstructure:"max_page_size"`
}

// CaptchaConfig holds captcha configuration
type CaptchaConfig struct {
	Enabled        bool          `mapstructure:"enabled"`
	Length         int           `mapstructure:"length"`
	ExpireDuration time.Duration `mapstructure:"expire_duration"`
	NoiseCount     int           `mapstructure:"noise_count"`
	DotCount       int           `mapstructure:"dot_count"`
}

// PDFConfig holds PDF generation configuration
type PDFConfig struct {
	TemplatePath string `mapstructure:"template_path"`
	TempPath     string `mapstructure:"temp_path"`
}

// ExcelConfig holds Excel generation configuration
type ExcelConfig struct {
	TemplatePath string `mapstructure:"template_path"`
	TempPath     string `mapstructure:"temp_path"`
}

// CacheConfig holds cache configuration
type CacheConfig struct {
	DefaultTTL    time.Duration `mapstructure:"default_ttl"`
	UserTTL       time.Duration `mapstructure:"user_ttl"`
	PermissionTTL time.Duration `mapstructure:"permission_ttl"`
	MenuTTL       time.Duration `mapstructure:"menu_ttl"`
	ProductTTL    time.Duration `mapstructure:"product_ttl"`
}

// APIConfig holds API configuration
type APIConfig struct {
	Prefix         string        `mapstructure:"prefix"`
	Timeout        time.Duration `mapstructure:"timeout"`
	MaxRequestSize string        `mapstructure:"max_request_size"`
}

// WorkerConfig holds background worker configuration
type WorkerConfig struct {
	Enabled     bool          `mapstructure:"enabled"`
	Concurrency int           `mapstructure:"concurrency"`
	MaxRetry    int           `mapstructure:"max_retry"`
	RetryDelay  time.Duration `mapstructure:"retry_delay"`
}

// HealthConfig holds health check configuration
type HealthConfig struct {
	Enabled  bool          `mapstructure:"enabled"`
	Path     string        `mapstructure:"path"`
	Interval time.Duration `mapstructure:"interval"`
}

// ExternalConfig holds external API configuration
type ExternalConfig struct {
	Timeout    time.Duration `mapstructure:"timeout"`
	MaxRetries int           `mapstructure:"max_retries"`
	RetryDelay time.Duration `mapstructure:"retry_delay"`
}

// TestConfig holds test configuration
type TestConfig struct {
	DBHost     string `mapstructure:"db_host"`
	DBPort     int    `mapstructure:"db_port"`
	DBName     string `mapstructure:"db_name"`
	DBUsername string `mapstructure:"db_username"`
	DBPassword string `mapstructure:"db_password"`
}

// Load reads configuration from environment variables and config files
func Load() (*Config, error) {
	var config Config

	// Set config file properties
	viper.SetConfigName(".env")
	viper.SetConfigType("env")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./")
	viper.AddConfigPath("../")

	// Enable reading from environment variables
	viper.AutomaticEnv()

	// Replace dots and dashes with underscores for environment variables
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_", "-", "_"))

	// Set default values
	setDefaults()

	// Read config file (optional)
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("error reading config file: %w", err)
		}
		log.Println("No config file found, using environment variables and defaults")
	}

	// Bind environment variables with custom mapping
	bindEnvironmentVariables()

	// Unmarshal into config struct
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("unable to decode config: %w", err)
	}

	// Validate configuration
	if err := validateConfig(&config); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return &config, nil
}

// setDefaults sets default configuration values
func setDefaults() {
	// App defaults
	viper.SetDefault("app.name", "Agro Marketplace API")
	viper.SetDefault("app.env", "development")
	viper.SetDefault("app.debug", true)
	viper.SetDefault("app.host", "localhost")
	viper.SetDefault("app.port", 8080)
	viper.SetDefault("app.url", "http://localhost:8080")
	viper.SetDefault("app.version", "1.0.0")
	viper.SetDefault("app.timezone", "Asia/Jakarta")

	// Server defaults
	viper.SetDefault("server.read_timeout", "30s")
	viper.SetDefault("server.write_timeout", "30s")
	viper.SetDefault("server.idle_timeout", "120s")
	viper.SetDefault("server.shutdown_timeout", "30s")

	// Rate limit defaults
	viper.SetDefault("rate_limit.requests_per_minute", 60)
	viper.SetDefault("rate_limit.burst_size", 10)
	viper.SetDefault("rate_limit.cleanup_interval", "1m")

	// Locale defaults
	viper.SetDefault("locale.default_language", "id")
	viper.SetDefault("locale.supported_languages", []string{"id", "en"})
	viper.SetDefault("locale.locale_path", "./locales")

	// Log defaults
	viper.SetDefault("log.level", "info")
	viper.SetDefault("log.format", "json")
	viper.SetDefault("log.output", "stdout")
	viper.SetDefault("log.file_path", "./storage/logs/app.log")
	viper.SetDefault("log.max_size", "100MB")
	viper.SetDefault("log.max_backups", 7)
	viper.SetDefault("log.max_age", 30)
	viper.SetDefault("log.compress", true)

	// Monitoring defaults
	viper.SetDefault("monitoring.prometheus_enabled", true)
	viper.SetDefault("monitoring.prometheus_port", 9090)
	viper.SetDefault("monitoring.prometheus_path", "/metrics")
	viper.SetDefault("monitoring.grafana_enabled", true)
	viper.SetDefault("monitoring.grafana_port", 3000)

	// CORS defaults
	viper.SetDefault("cors.allowed_origins", []string{"*"})
	viper.SetDefault("cors.allowed_methods", []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"})
	viper.SetDefault("cors.allowed_headers", []string{"Origin", "Content-Type", "Accept", "Authorization", "Cache-Control", "X-Requested-With"})
	viper.SetDefault("cors.allow_credentials", true)
	viper.SetDefault("cors.max_age", 86400)

	// Security defaults
	viper.SetDefault("security.content_type_nosniff", true)
	viper.SetDefault("security.frame_deny", true)
	viper.SetDefault("security.xss_protection", true)
	viper.SetDefault("security.hsts_max_age", 31536000)
	viper.SetDefault("security.hsts_include_subdomains", true)
	viper.SetDefault("security.hsts_preload", true)

	// Upload defaults
	viper.SetDefault("upload.max_size", "10MB")
	viper.SetDefault("upload.allowed_file_types", []string{"jpg", "jpeg", "png", "gif", "pdf", "doc", "docx", "xls", "xlsx"})
	viper.SetDefault("upload.upload_path", "./storage/app/public/uploads")

	// Pagination defaults
	viper.SetDefault("pagination.default_page_size", 10)
	viper.SetDefault("pagination.max_page_size", 100)

	// Captcha defaults
	viper.SetDefault("captcha.enabled", true)
	viper.SetDefault("captcha.length", 6)
	viper.SetDefault("captcha.expire_duration", "5m")
	viper.SetDefault("captcha.noise_count", 5)
	viper.SetDefault("captcha.dot_count", 80)

	// PDF defaults
	viper.SetDefault("pdf.template_path", "./resources/templates/pdf")
	viper.SetDefault("pdf.temp_path", "./storage/temp/pdf")

	// Excel defaults
	viper.SetDefault("excel.template_path", "./resources/templates/excel")
	viper.SetDefault("excel.temp_path", "./storage/temp/excel")

	// Cache defaults
	viper.SetDefault("cache.default_ttl", "3600s")
	viper.SetDefault("cache.user_ttl", "1800s")
	viper.SetDefault("cache.permission_ttl", "7200s")
	viper.SetDefault("cache.menu_ttl", "3600s")
	viper.SetDefault("cache.product_ttl", "1800s")

	// API defaults
	viper.SetDefault("api.prefix", "/api/v1")
	viper.SetDefault("api.timeout", "30s")
	viper.SetDefault("api.max_request_size", "32MB")

	// Worker defaults
	viper.SetDefault("worker.enabled", true)
	viper.SetDefault("worker.concurrency", 5)
	viper.SetDefault("worker.max_retry", 3)
	viper.SetDefault("worker.retry_delay", "30s")

	// Health defaults
	viper.SetDefault("health.enabled", true)
	viper.SetDefault("health.path", "/health")
	viper.SetDefault("health.interval", "30s")

	// External defaults
	viper.SetDefault("external.timeout", "30s")
	viper.SetDefault("external.max_retries", 3)
	viper.SetDefault("external.retry_delay", "1s")
}

// bindEnvironmentVariables binds environment variables to config keys
func bindEnvironmentVariables() {
	// App
	viper.BindEnv("app.name", "APP_NAME")
	viper.BindEnv("app.env", "APP_ENV")
	viper.BindEnv("app.debug", "APP_DEBUG")
	viper.BindEnv("app.host", "APP_HOST")
	viper.BindEnv("app.port", "APP_PORT")
	viper.BindEnv("app.url", "APP_URL")
	viper.BindEnv("app.version", "APP_VERSION")
	viper.BindEnv("app.timezone", "APP_TIMEZONE")

	// Server
	viper.BindEnv("server.read_timeout", "SERVER_READ_TIMEOUT")
	viper.BindEnv("server.write_timeout", "SERVER_WRITE_TIMEOUT")
	viper.BindEnv("server.idle_timeout", "SERVER_IDLE_TIMEOUT")
	viper.BindEnv("server.shutdown_timeout", "SERVER_SHUTDOWN_TIMEOUT")

	// Rate Limit
	viper.BindEnv("rate_limit.requests_per_minute", "RATE_LIMIT_REQUESTS_PER_MINUTE")
	viper.BindEnv("rate_limit.burst_size", "RATE_LIMIT_BURST_SIZE")
	viper.BindEnv("rate_limit.cleanup_interval", "RATE_LIMIT_CLEANUP_INTERVAL")

	// Locale
	viper.BindEnv("locale.default_language", "DEFAULT_LANGUAGE")
	viper.BindEnv("locale.supported_languages", "SUPPORTED_LANGUAGES")
	viper.BindEnv("locale.locale_path", "LOCALE_PATH")

	// Log
	viper.BindEnv("log.level", "LOG_LEVEL")
	viper.BindEnv("log.format", "LOG_FORMAT")
	viper.BindEnv("log.output", "LOG_OUTPUT")
	viper.BindEnv("log.file_path", "LOG_FILE_PATH")
	viper.BindEnv("log.max_size", "LOG_MAX_SIZE")
	viper.BindEnv("log.max_backups", "LOG_MAX_BACKUPS")
	viper.BindEnv("log.max_age", "LOG_MAX_AGE")
	viper.BindEnv("log.compress", "LOG_COMPRESS")

	// Monitoring
	viper.BindEnv("monitoring.prometheus_enabled", "PROMETHEUS_ENABLED")
	viper.BindEnv("monitoring.prometheus_port", "PROMETHEUS_PORT")
	viper.BindEnv("monitoring.prometheus_path", "PROMETHEUS_PATH")
	viper.BindEnv("monitoring.grafana_enabled", "GRAFANA_ENABLED")
	viper.BindEnv("monitoring.grafana_port", "GRAFANA_PORT")
	viper.BindEnv("monitoring.grafana_admin_user", "GRAFANA_ADMIN_USER")
	viper.BindEnv("monitoring.grafana_admin_password", "GRAFANA_ADMIN_PASSWORD")

	// CORS
	viper.BindEnv("cors.allowed_origins", "CORS_ALLOWED_ORIGINS")
	viper.BindEnv("cors.allowed_methods", "CORS_ALLOWED_METHODS")
	viper.BindEnv("cors.allowed_headers", "CORS_ALLOWED_HEADERS")
	viper.BindEnv("cors.exposed_headers", "CORS_EXPOSED_HEADERS")
	viper.BindEnv("cors.allow_credentials", "CORS_ALLOW_CREDENTIALS")
	viper.BindEnv("cors.max_age", "CORS_MAX_AGE")

	// Security
	viper.BindEnv("security.content_type_nosniff", "SECURITY_CONTENT_TYPE_NOSNIFF")
	viper.BindEnv("security.frame_deny", "SECURITY_FRAME_DENY")
	viper.BindEnv("security.xss_protection", "SECURITY_XSS_PROTECTION")
	viper.BindEnv("security.hsts_max_age", "SECURITY_HSTS_MAX_AGE")
	viper.BindEnv("security.hsts_include_subdomains", "SECURITY_HSTS_INCLUDE_SUBDOMAINS")
	viper.BindEnv("security.hsts_preload", "SECURITY_HSTS_PRELOAD")

	// Upload
	viper.BindEnv("upload.max_size", "MAX_UPLOAD_SIZE")
	viper.BindEnv("upload.allowed_file_types", "ALLOWED_FILE_TYPES")
	viper.BindEnv("upload.upload_path", "UPLOAD_PATH")

	// Pagination
	viper.BindEnv("pagination.default_page_size", "DEFAULT_PAGE_SIZE")
	viper.BindEnv("pagination.max_page_size", "MAX_PAGE_SIZE")

	// Captcha
	viper.BindEnv("captcha.enabled", "CAPTCHA_ENABLED")
	viper.BindEnv("captcha.length", "CAPTCHA_LENGTH")
	viper.BindEnv("captcha.expire_duration", "CAPTCHA_EXPIRE_DURATION")
	viper.BindEnv("captcha.noise_count", "CAPTCHA_NOISE_COUNT")
	viper.BindEnv("captcha.dot_count", "CAPTCHA_DOT_COUNT")

	// PDF
	viper.BindEnv("pdf.template_path", "PDF_TEMPLATE_PATH")
	viper.BindEnv("pdf.temp_path", "PDF_TEMP_PATH")

	// Excel
	viper.BindEnv("excel.template_path", "EXCEL_TEMPLATE_PATH")
	viper.BindEnv("excel.temp_path", "EXCEL_TEMP_PATH")

	// Cache
	viper.BindEnv("cache.default_ttl", "CACHE_DEFAULT_TTL")
	viper.BindEnv("cache.user_ttl", "CACHE_USER_TTL")
	viper.BindEnv("cache.permission_ttl", "CACHE_PERMISSION_TTL")
	viper.BindEnv("cache.menu_ttl", "CACHE_MENU_TTL")
	viper.BindEnv("cache.product_ttl", "CACHE_PRODUCT_TTL")

	// API
	viper.BindEnv("api.prefix", "API_PREFIX")
	viper.BindEnv("api.timeout", "API_TIMEOUT")
	viper.BindEnv("api.max_request_size", "API_MAX_REQUEST_SIZE")

	// Worker
	viper.BindEnv("worker.enabled", "WORKER_ENABLED")
	viper.BindEnv("worker.concurrency", "WORKER_CONCURRENCY")
	viper.BindEnv("worker.max_retry", "JOB_MAX_RETRY")
	viper.BindEnv("worker.retry_delay", "JOB_RETRY_DELAY")

	// Health
	viper.BindEnv("health.enabled", "HEALTH_CHECK_ENABLED")
	viper.BindEnv("health.path", "HEALTH_CHECK_PATH")
	viper.BindEnv("health.interval", "HEALTH_CHECK_INTERVAL")

	// External
	viper.BindEnv("external.timeout", "EXTERNAL_API_TIMEOUT")
	viper.BindEnv("external.max_retries", "EXTERNAL_API_MAX_RETRIES")
	viper.BindEnv("external.retry_delay", "EXTERNAL_API_RETRY_DELAY")

	// Test
	viper.BindEnv("test.db_host", "TEST_DB_HOST")
	viper.BindEnv("test.db_port", "TEST_DB_PORT")
	viper.BindEnv("test.db_name", "TEST_DB_NAME")
	viper.BindEnv("test.db_username", "TEST_DB_USERNAME")
	viper.BindEnv("test.db_password", "TEST_DB_PASSWORD")
}

// validateConfig validates the configuration
func validateConfig(config *Config) error {
	if config.App.Name == "" {
		return fmt.Errorf("app name is required")
	}

	if config.App.Port <= 0 || config.App.Port > 65535 {
		return fmt.Errorf("invalid app port: %d", config.App.Port)
	}

	if config.Database.Host == "" {
		return fmt.Errorf("database host is required")
	}

	if config.Database.Name == "" {
		return fmt.Errorf("database name is required")
	}

	if config.JWT.Secret == "" {
		return fmt.Errorf("JWT secret is required")
	}

	return nil
}

// IsProduction returns true if the app is running in production mode
func (c *Config) IsProduction() bool {
	return c.App.Env == "production"
}

// IsDevelopment returns true if the app is running in development mode
func (c *Config) IsDevelopment() bool {
	return c.App.Env == "development" || c.App.Env == "local"
}

// IsDebug returns true if debug mode is enabled
func (c *Config) IsDebug() bool {
	return c.App.Debug
}

// GetAddress returns the server address
func (c *Config) GetAddress() string {
	return fmt.Sprintf("%s:%d", c.App.Host, c.App.Port)
}
