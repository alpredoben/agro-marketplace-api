package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

// RedisConfig holds Redis configuration
type RedisConfig struct {
	Host         string        `mapstructure:"host"`
	Port         int           `mapstructure:"port"`
	Password     string        `mapstructure:"password"`
	DB           int           `mapstructure:"db"`
	PoolSize     int           `mapstructure:"pool_size"`
	MinIdleConns int           `mapstructure:"min_idle_conns"`
	MaxRetries   int           `mapstructure:"max_retries"`
	RetryDelay   time.Duration `mapstructure:"retry_delay"`

	// Connection settings
	DialTimeout  time.Duration `mapstructure:"dial_timeout"`
	ReadTimeout  time.Duration `mapstructure:"read_timeout"`
	WriteTimeout time.Duration `mapstructure:"write_timeout"`

	// Pool settings
	PoolTimeout   time.Duration `mapstructure:"pool_timeout"`
	IdleTimeout   time.Duration `mapstructure:"idle_timeout"`
	IdleCheckFreq time.Duration `mapstructure:"idle_check_frequency"`
	MaxConnAge    time.Duration `mapstructure:"max_conn_age"`

	// Cluster settings (for Redis Cluster)
	Cluster RedisClusterConfig `mapstructure:"cluster"`

	// Sentinel settings (for Redis Sentinel)
	Sentinel RedisSentinelConfig `mapstructure:"sentinel"`

	// TLS settings
	TLS RedisTLSConfig `mapstructure:"tls"`

	// Key prefix for namespacing
	KeyPrefix string `mapstructure:"key_prefix"`

	// Database indices for different purposes
	Databases RedisDatabaseConfig `mapstructure:"databases"`
}

// RedisClusterConfig holds Redis Cluster configuration
type RedisClusterConfig struct {
	Enabled        bool     `mapstructure:"enabled"`
	Addresses      []string `mapstructure:"addresses"`
	MaxRedirects   int      `mapstructure:"max_redirects"`
	ReadOnly       bool     `mapstructure:"read_only"`
	RouteByLatency bool     `mapstructure:"route_by_latency"`
	RouteRandomly  bool     `mapstructure:"route_randomly"`
	ClusterSlots   func()   `mapstructure:"-"`

	// Failover settings
	FailoverTimeout time.Duration `mapstructure:"failover_timeout"`
}

// RedisSentinelConfig holds Redis Sentinel configuration
type RedisSentinelConfig struct {
	Enabled      bool     `mapstructure:"enabled"`
	MasterName   string   `mapstructure:"master_name"`
	Addresses    []string `mapstructure:"addresses"`
	SentinelAuth string   `mapstructure:"sentinel_auth"`

	// Failover settings
	MasterAuth      string        `mapstructure:"master_auth"`
	SlaveAuth       string        `mapstructure:"slave_auth"`
	FailoverTimeout time.Duration `mapstructure:"failover_timeout"`
}

// RedisTLSConfig holds Redis TLS configuration
type RedisTLSConfig struct {
	Enabled            bool   `mapstructure:"enabled"`
	CertFile           string `mapstructure:"cert_file"`
	KeyFile            string `mapstructure:"key_file"`
	CAFile             string `mapstructure:"ca_file"`
	InsecureSkipVerify bool   `mapstructure:"insecure_skip_verify"`
	ServerName         string `mapstructure:"server_name"`
}

// RedisDatabaseConfig holds database indices for different purposes
type RedisDatabaseConfig struct {
	Cache        int `mapstructure:"cache"`
	Session      int `mapstructure:"session"`
	RateLimit    int `mapstructure:"rate_limit"`
	Queue        int `mapstructure:"queue"`
	Lock         int `mapstructure:"lock"`
	Metrics      int `mapstructure:"metrics"`
	Notification int `mapstructure:"notification"`
}

// LoadRedisConfig loads Redis configuration with environment variable binding
func LoadRedisConfig() {
	// Basic Redis settings
	viper.BindEnv("redis.host", "REDIS_HOST")
	viper.BindEnv("redis.port", "REDIS_PORT")
	viper.BindEnv("redis.password", "REDIS_PASSWORD")
	viper.BindEnv("redis.db", "REDIS_DB")
	viper.BindEnv("redis.pool_size", "REDIS_POOL_SIZE")
	viper.BindEnv("redis.min_idle_conns", "REDIS_MIN_IDLE_CONNS")
	viper.BindEnv("redis.max_retries", "REDIS_MAX_RETRIES")
	viper.BindEnv("redis.retry_delay", "REDIS_RETRY_DELAY")

	// Connection timeout settings
	viper.BindEnv("redis.dial_timeout", "REDIS_DIAL_TIMEOUT")
	viper.BindEnv("redis.read_timeout", "REDIS_READ_TIMEOUT")
	viper.BindEnv("redis.write_timeout", "REDIS_WRITE_TIMEOUT")

	// Pool settings
	viper.BindEnv("redis.pool_timeout", "REDIS_POOL_TIMEOUT")
	viper.BindEnv("redis.idle_timeout", "REDIS_IDLE_TIMEOUT")
	viper.BindEnv("redis.idle_check_frequency", "REDIS_IDLE_CHECK_FREQUENCY")
	viper.BindEnv("redis.max_conn_age", "REDIS_MAX_CONN_AGE")

	// Cluster settings
	viper.BindEnv("redis.cluster.enabled", "REDIS_CLUSTER_ENABLED")
	viper.BindEnv("redis.cluster.addresses", "REDIS_CLUSTER_ADDRESSES")
	viper.BindEnv("redis.cluster.max_redirects", "REDIS_CLUSTER_MAX_REDIRECTS")
	viper.BindEnv("redis.cluster.read_only", "REDIS_CLUSTER_READ_ONLY")
	viper.BindEnv("redis.cluster.route_by_latency", "REDIS_CLUSTER_ROUTE_BY_LATENCY")
	viper.BindEnv("redis.cluster.route_randomly", "REDIS_CLUSTER_ROUTE_RANDOMLY")
	viper.BindEnv("redis.cluster.failover_timeout", "REDIS_CLUSTER_FAILOVER_TIMEOUT")

	// Sentinel settings
	viper.BindEnv("redis.sentinel.enabled", "REDIS_SENTINEL_ENABLED")
	viper.BindEnv("redis.sentinel.master_name", "REDIS_SENTINEL_MASTER_NAME")
	viper.BindEnv("redis.sentinel.addresses", "REDIS_SENTINEL_ADDRESSES")
	viper.BindEnv("redis.sentinel.sentinel_auth", "REDIS_SENTINEL_AUTH")
	viper.BindEnv("redis.sentinel.master_auth", "REDIS_SENTINEL_MASTER_AUTH")
	viper.BindEnv("redis.sentinel.slave_auth", "REDIS_SENTINEL_SLAVE_AUTH")
	viper.BindEnv("redis.sentinel.failover_timeout", "REDIS_SENTINEL_FAILOVER_TIMEOUT")

	// TLS settings
	viper.BindEnv("redis.tls.enabled", "REDIS_TLS_ENABLED")
	viper.BindEnv("redis.tls.cert_file", "REDIS_TLS_CERT_FILE")
	viper.BindEnv("redis.tls.key_file", "REDIS_TLS_KEY_FILE")
	viper.BindEnv("redis.tls.ca_file", "REDIS_TLS_CA_FILE")
	viper.BindEnv("redis.tls.insecure_skip_verify", "REDIS_TLS_INSECURE_SKIP_VERIFY")
	viper.BindEnv("redis.tls.server_name", "REDIS_TLS_SERVER_NAME")

	// Key prefix and database settings
	viper.BindEnv("redis.key_prefix", "REDIS_KEY_PREFIX")
	viper.BindEnv("redis.databases.cache", "REDIS_DB_CACHE")
	viper.BindEnv("redis.databases.session", "REDIS_DB_SESSION")
	viper.BindEnv("redis.databases.rate_limit", "REDIS_DB_RATE_LIMIT")
	viper.BindEnv("redis.databases.queue", "REDIS_DB_QUEUE")
	viper.BindEnv("redis.databases.lock", "REDIS_DB_LOCK")
	viper.BindEnv("redis.databases.metrics", "REDIS_DB_METRICS")
	viper.BindEnv("redis.databases.notification", "REDIS_DB_NOTIFICATION")
}

// SetRedisDefaults sets default values for Redis configuration
func SetRedisDefaults() {
	// Basic Redis defaults
	viper.SetDefault("redis.host", "localhost")
	viper.SetDefault("redis.port", 6379)
	viper.SetDefault("redis.password", "")
	viper.SetDefault("redis.db", 0)
	viper.SetDefault("redis.pool_size", 10)
	viper.SetDefault("redis.min_idle_conns", 5)
	viper.SetDefault("redis.max_retries", 3)
	viper.SetDefault("redis.retry_delay", "1s")

	// Connection timeout defaults
	viper.SetDefault("redis.dial_timeout", "5s")
	viper.SetDefault("redis.read_timeout", "3s")
	viper.SetDefault("redis.write_timeout", "3s")

	// Pool defaults
	viper.SetDefault("redis.pool_timeout", "4s")
	viper.SetDefault("redis.idle_timeout", "5m")
	viper.SetDefault("redis.idle_check_frequency", "1m")
	viper.SetDefault("redis.max_conn_age", "0s")

	// Cluster defaults
	viper.SetDefault("redis.cluster.enabled", false)
	viper.SetDefault("redis.cluster.max_redirects", 3)
	viper.SetDefault("redis.cluster.read_only", false)
	viper.SetDefault("redis.cluster.route_by_latency", false)
	viper.SetDefault("redis.cluster.route_randomly", false)
	viper.SetDefault("redis.cluster.failover_timeout", "3s")

	// Sentinel defaults
	viper.SetDefault("redis.sentinel.enabled", false)
	viper.SetDefault("redis.sentinel.failover_timeout", "3s")

	// TLS defaults
	viper.SetDefault("redis.tls.enabled", false)
	viper.SetDefault("redis.tls.insecure_skip_verify", false)

	// Key prefix and database defaults
	viper.SetDefault("redis.key_prefix", "agro:")
	viper.SetDefault("redis.databases.cache", 0)
	viper.SetDefault("redis.databases.session", 1)
	viper.SetDefault("redis.databases.rate_limit", 2)
	viper.SetDefault("redis.databases.queue", 3)
	viper.SetDefault("redis.databases.lock", 4)
	viper.SetDefault("redis.databases.metrics", 5)
	viper.SetDefault("redis.databases.notification", 6)
}

// GetRedisAddr returns the Redis server address
func (r *RedisConfig) GetRedisAddr() string {
	return fmt.Sprintf("%s:%d", r.Host, r.Port)
}

// GetRedisURL returns the Redis connection URL
func (r *RedisConfig) GetRedisURL() string {
	if r.Password != "" {
		return fmt.Sprintf("redis://:%s@%s:%d/%d", r.Password, r.Host, r.Port, r.DB)
	}
	return fmt.Sprintf("redis://%s:%d/%d", r.Host, r.Port, r.DB)
}

// IsClusterEnabled returns true if Redis cluster is enabled
func (r *RedisConfig) IsClusterEnabled() bool {
	return r.Cluster.Enabled
}

// IsSentinelEnabled returns true if Redis sentinel is enabled
func (r *RedisConfig) IsSentinelEnabled() bool {
	return r.Sentinel.Enabled
}

// IsTLSEnabled returns true if TLS is enabled
func (r *RedisConfig) IsTLSEnabled() bool {
	return r.TLS.Enabled
}

// GetCacheDB returns the cache database configuration
func (r *RedisConfig) GetCacheDB() int {
	return r.Databases.Cache
}

// GetSessionDB returns the session database configuration
func (r *RedisConfig) GetSessionDB() int {
	return r.Databases.Session
}

// GetRateLimitDB returns the rate limit database configuration
func (r *RedisConfig) GetRateLimitDB() int {
	return r.Databases.RateLimit
}

// GetQueueDB returns the queue database configuration
func (r *RedisConfig) GetQueueDB() int {
	return r.Databases.Queue
}

// GetLockDB returns the lock database configuration
func (r *RedisConfig) GetLockDB() int {
	return r.Databases.Lock
}

// GetMetricsDB returns the metrics database configuration
func (r *RedisConfig) GetMetricsDB() int {
	return r.Databases.Metrics
}

// GetNotificationDB returns the notification database configuration
func (r *RedisConfig) GetNotificationDB() int {
	return r.Databases.Notification
}

// GetKeyWithPrefix returns a key with the configured prefix
func (r *RedisConfig) GetKeyWithPrefix(key string) string {
	if r.KeyPrefix == "" {
		return key
	}
	return r.KeyPrefix + key
}

// ValidateRedisConfig validates the Redis configuration
func (r *RedisConfig) ValidateRedisConfig() error {
	if r.Host == "" {
		return fmt.Errorf("redis host is required")
	}

	if r.Port <= 0 || r.Port > 65535 {
		return fmt.Errorf("invalid redis port: %d", r.Port)
	}

	if r.DB < 0 || r.DB > 15 {
		return fmt.Errorf("invalid redis database index: %d (must be 0-15)", r.DB)
	}

	if r.PoolSize <= 0 {
		return fmt.Errorf("redis pool size must be greater than 0")
	}

	if r.MinIdleConns < 0 {
		return fmt.Errorf("redis min idle connections cannot be negative")
	}

	if r.MinIdleConns > r.PoolSize {
		return fmt.Errorf("redis min idle connections cannot be greater than pool size")
	}

	if r.MaxRetries < 0 {
		return fmt.Errorf("redis max retries cannot be negative")
	}

	// Validate cluster configuration
	if r.Cluster.Enabled {
		if len(r.Cluster.Addresses) == 0 {
			return fmt.Errorf("redis cluster addresses are required when cluster is enabled")
		}

		if r.Cluster.MaxRedirects < 0 {
			return fmt.Errorf("redis cluster max redirects cannot be negative")
		}
	}

	// Validate sentinel configuration
	if r.Sentinel.Enabled {
		if r.Sentinel.MasterName == "" {
			return fmt.Errorf("redis sentinel master name is required when sentinel is enabled")
		}

		if len(r.Sentinel.Addresses) == 0 {
			return fmt.Errorf("redis sentinel addresses are required when sentinel is enabled")
		}
	}

	// Validate TLS configuration
	if r.TLS.Enabled {
		if r.TLS.CertFile != "" && r.TLS.KeyFile == "" {
			return fmt.Errorf("redis TLS key file is required when cert file is provided")
		}

		if r.TLS.KeyFile != "" && r.TLS.CertFile == "" {
			return fmt.Errorf("redis TLS cert file is required when key file is provided")
		}
	}

	return nil
}
