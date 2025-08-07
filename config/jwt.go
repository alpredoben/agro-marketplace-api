package config

import (
	"time"

	"github.com/spf13/viper"
)

type JWTConfig struct {
	Secret                string        `mapstructure:"secret"`
	ExpireDuration        time.Duration `mapstructure:"expire_duration"`
	RefreshExpireDuration time.Duration `mapstructure:"refresh_expire_duration"`
	Issuer                string        `mapstructure:"issuer"`
	Audience              string        `mapstructure:"audience"`
	Algorithm             string        `mapstructure:"algorithm"`
	RefreshTokenLength    int           `mapstructure:"refresh_token_length"`
	BlacklistEnabled      bool          `mapstructure:"blacklist_enabled"`
	BlacklistTTL          time.Duration `mapstructure:"blacklist_ttl"`
}

func LoadJWTConfig() {
	viper.BindEnv("jwt.secret", "JWT_SECRET")
	viper.BindEnv("jwt.expire_duration", "JWT_EXPIRE_DURATION")
	viper.BindEnv("jwt.refresh_expire_duration", "JWT_REFRESH_EXPIRE_DURATION")
	viper.BindEnv("jwt.issuer", "JWT_ISSUER")
	viper.BindEnv("jwt.audience", "JWT_AUDIENCE")

	viper.BindEnv("jwt.algorithm", "JWT_ALGORITHM")
	viper.BindEnv("jwt.refresh_token_length", "JWT_REFRESH_TOKEN_LENGTH")
	viper.BindEnv("jwt.blacklist_enabled", "JWT_BLACKLIST_ENABLED")
	viper.BindEnv("jwt.blacklist_ttl", "JWT_BLACKLIST_TTL")
}

func SetJWTDefaults() {
	viper.SetDefault("jwt.secret", "yourSecret")
	viper.SetDefault("jwt.expire_duration", "24h")
	viper.SetDefault("jwt.refresh_expire_duration", "168h")
	viper.SetDefault("jwt.issuer", "agro-marketplace-api")
	viper.SetDefault("jwt.audience", "agro-marketplace-app")
	viper.SetDefault("jwt.algorithm", "HS256")
	viper.SetDefault("jwt.refresh_token_length", 32)
	viper.SetDefault("jwt.blacklist_enabled", true)
	viper.SetDefault("jwt.blacklist_ttl", "24h")
}
