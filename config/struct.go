package config

import (
	"golangpdf/pkg/database"
)

type Config struct {
	App       AppConfig
	Database  database.DBConfig       `yaml:"database"`
	JWT       JWTConfig               `yaml:"jwt"`
	HTTP      HTTPConfig              `yaml:"http"`
	Inventory InventoryConfig         `yaml:"inventory"`
	SSO       SSOConfig               `yaml:"sso"`
	SMTP      SMTPConfig              `yaml:"smtp"`
	WhatsApp  WhatsAppMessagingConfig `yaml:"whatsapp"  mapstructure:"whatsapp"`
	Promo     PromoConfig             `yaml:"promo" mapstructure:"promo"`
	Price     PriceConfig             `yaml:"price" mapstructure:"price"`
}

type WhatsAppMessagingConfig struct {
	MessagesBaseURL string `yaml:"messages_base_url" mapstructure:"messages_base_url"`
	MessagesPath    string `yaml:"messages_path"     mapstructure:"messages_path"`
	DefaultClientID string `yaml:"default_client_id" mapstructure:"default_client_id"`
	APIKey          string `yaml:"api_key"           mapstructure:"api_key"`
}

type AppConfig struct {
	Name        string `yaml:"name"         mapstructure:"name"`
	Version     string `yaml:"version"      mapstructure:"version"`
	Environment string `yaml:"environment"  mapstructure:"environment"`
	BackendURL  string `yaml:"backend_url"  mapstructure:"backend_url"`
	FrontendURL string `yaml:"frontend_url" mapstructure:"frontend_url"`
	DisableRBAC bool   `yaml:"disable_rbac" mapstructure:"disable_rbac"`
}

type JWTConfig struct {
	SecretKey             string `yaml:"secret_key"             mapstructure:"secret_key"`
	AccessExpirationHours int    `yaml:"access_expiration_hours" mapstructure:"access_expiration_hours"`
	RefreshExpirationDays int    `yaml:"refresh_expiration_days" mapstructure:"refresh_expiration_days"`
}

type HTTPConfig struct {
	Port                  int      `yaml:"port"`
	AllowedOrigins        []string `yaml:"allowed_origins"              mapstructure:"allowed_origins"`
	ReadTimeoutSecs       int      `yaml:"read_timeout_secs"            mapstructure:"read_timeout_secs"`
	WriteTimeoutSecs      int      `yaml:"write_timeout_secs"           mapstructure:"write_timeout_secs"`
	ReadHeaderTimeoutSecs int      `yaml:"read_header_timeout_secs"     mapstructure:"read_header_timeout_secs"`
	ClientTimeoutSecs     int      `yaml:"client_timeout_secs"          mapstructure:"client_timeout_secs"`
}

type SSOConfig struct {
	HRISBaseURL string `yaml:"hris_base_url" mapstructure:"hris_base_url"`
	ClientID    string `yaml:"client_id"     mapstructure:"client_id"`
	HRISAPIKey  string `yaml:"hris_api_key"  mapstructure:"hris_api_key"`
	DefaultRole string `yaml:"default_role"  mapstructure:"default_role"`
}

type InventoryConfig struct {
	ApprovalRole          string   `yaml:"approval_role"            mapstructure:"approval_role"`
	ProposalApprovalRoles []string `yaml:"proposal_approval_roles"  mapstructure:"proposal_approval_roles"`
}

type PromoConfig struct {
	ApprovalRole []string `yaml:"approval_roles" mapstructure:"approval_roles"`
}

type PriceConfig struct {
	ApprovalRole string `yaml:"approval_role" mapstructure:"approval_role"`
}

type SMTPConfig struct {
	Host     string `yaml:"host"     mapstructure:"host"`
	Port     int    `yaml:"port"     mapstructure:"port"`
	Username string `yaml:"username" mapstructure:"username"`
	Password string `yaml:"password" mapstructure:"password"`
	From     string `yaml:"from"     mapstructure:"from"`
}
