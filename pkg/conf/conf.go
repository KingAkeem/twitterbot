package conf

import "github.com/spf13/viper"

func SetDefaults() {
	viper.SetDefault("BASE_URL", "https://api.twitter.com/2")
	viper.SetDefault("TOKEN_URL", "https://api.twitter.com/2/oauth2/token")
	viper.SetDefault("PORT", ":8081")
	viper.SetDefault("TWITTERBOT_MODE", "api")
	viper.AutomaticEnv()
}

func LoadConfig(path string) error {
	// setup authentication configuration
	SetDefaults()
	viper.SetConfigName("twitterbot")
	viper.SetConfigType("env")
	viper.AddConfigPath(path)
	return viper.ReadInConfig()
}
