package config

import (
	"strings"

	"github.com/spf13/viper"
)

func LoadConfig(configPath string, envPath string) (*Config, error) {
	v := viper.New()

	v.SetConfigFile(configPath)
	v.SetConfigType("yaml")

	if err := v.ReadInConfig(); err != nil {
		return nil, err
	}

	if envPath != "" {
		v.SetConfigFile(envPath)
		if err := v.MergeInConfig(); err != nil {
			return nil, err
		}
	}

	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}
	if strings.TrimSpace(cfg.WhatsApp.APIKey) == "" {
		cfg.WhatsApp.APIKey = strings.TrimSpace(v.GetString("whatsapp_http.api_key"))
	}

	return &cfg, nil
}
