package config

import "github.com/spf13/viper"

type PasswordConfig struct {
	HashCost         int  `mapstructure:"hash_cost"`
	MinLength        int  `mapstructure:"min_length"`
	RequireUppercase bool `mapstructure:"require_uppercase"`
	RequireLowercase bool `mapstructure:"require_lowercase"`
	RequireNumber    bool `mapstructure:"require_number"`
	RequireSpecial   bool `mapstructure:"require_special"`
}

func LoadPasswordConfig() {
	viper.BindEnv("password.hash_cost", "PASSWORD_HASH_COST")
	viper.BindEnv("password.min_length", "PASSWORD_MIN_LENGTH")
	viper.BindEnv("password.require_uppercase", "PASSWORD_REQUIRE_UPPERCASE")
	viper.BindEnv("password.require_lowercase", "PASSWORD_REQUIRE_LOWERCASE")
	viper.BindEnv("password.require_number", "PASSWORD_REQUIRE_NUMBER")
	viper.BindEnv("password.require_special", "PASSWORD_REQUIRE_SPECIAL")
}

func SetPasswordDefaults() {
	viper.SetDefault("password.hash_cost", 12)
	viper.SetDefault("password.min_length", 8)
	viper.SetDefault("password.require_uppercase", true)
	viper.SetDefault("password.require_lowercase", true)
	viper.SetDefault("password.require_number", true)
	viper.SetDefault("password.require_special", true)
}
