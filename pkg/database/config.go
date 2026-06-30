package database

import "fmt"

type DBConfig struct {
	Host               string `yaml:"host"                 mapstructure:"host"`
	Port               int    `yaml:"port"                 mapstructure:"port"`
	User               string `yaml:"user"                 mapstructure:"user"`
	Password           string `yaml:"password"             mapstructure:"password"`
	Name               string `yaml:"name"                 mapstructure:"name"`
	SSLMode            string `yaml:"ssl_mode"             mapstructure:"ssl_mode"`
	MaxOpenConns       int    `yaml:"max_open_conns"       mapstructure:"max_open_conns"`
	MaxIdleConns       int    `yaml:"max_idle_conns"       mapstructure:"max_idle_conns"`
	MaxLifetimeMinutes int    `yaml:"max_lifetime_minutes" mapstructure:"max_lifetime_minutes"`
}

func (c DBConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.Name, c.SSLMode,
	)
}
