package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

// Config is the root configuration for KubeVigil.
type Config struct {
	// General settings
	LogLevel  string `mapstructure:"log_level" yaml:"log_level"`
	Language  string `mapstructure:"language" yaml:"language"` // "zh" or "en"
	DataDir   string `mapstructure:"data_dir" yaml:"data_dir"`

	// Kubernetes connection
	Kubernetes KubernetesConfig `mapstructure:"kubernetes" yaml:"kubernetes"`

	// Prometheus connection (optional)
	Prometheus PrometheusConfig `mapstructure:"prometheus" yaml:"prometheus"`

	// AI/LLM provider configuration
	AI AIConfig `mapstructure:"ai" yaml:"ai"`

	// Notification channels
	Notifiers NotifierConfig `mapstructure:"notifiers" yaml:"notifiers"`

	// Scanning settings
	Scanner ScannerConfig `mapstructure:"scanner" yaml:"scanner"`

	// Web server settings
	Server ServerConfig `mapstructure:"server" yaml:"server"`
}

// KubernetesConfig holds K8s connection settings.
type KubernetesConfig struct {
	// Kubeconfig path. Empty means in-cluster or default ~/.kube/config
	Kubeconfig string   `mapstructure:"kubeconfig" yaml:"kubeconfig"`
	// Namespaces to watch. Empty means all namespaces.
	Namespaces []string `mapstructure:"namespaces" yaml:"namespaces"`
	// Namespaces to exclude from scanning.
	ExcludeNamespaces []string `mapstructure:"exclude_namespaces" yaml:"exclude_namespaces"`
}

// PrometheusConfig holds Prometheus connection settings.
type PrometheusConfig struct {
	Enabled  bool   `mapstructure:"enabled" yaml:"enabled"`
	Endpoint string `mapstructure:"endpoint" yaml:"endpoint"`
	// Optional basic auth
	Username string `mapstructure:"username" yaml:"username"`
	Password string `mapstructure:"password" yaml:"password"`
}

// AIConfig defines which LLM provider to use and how.
type AIConfig struct {
	// Active provider name: "ollama", "openai", "deepseek", "qianwen", "gemini", "custom"
	Provider string `mapstructure:"provider" yaml:"provider"`
	// Per-provider settings
	Ollama   OllamaConfig   `mapstructure:"ollama" yaml:"ollama"`
	OpenAI   OpenAIConfig   `mapstructure:"openai" yaml:"openai"`
	DeepSeek DeepSeekConfig `mapstructure:"deepseek" yaml:"deepseek"`
	QianWen  QianWenConfig  `mapstructure:"qianwen" yaml:"qianwen"`
	Gemini   GeminiConfig   `mapstructure:"gemini" yaml:"gemini"`
	Custom   CustomConfig   `mapstructure:"custom" yaml:"custom"`
	// Token budget per analysis call (0 = no limit)
	MaxTokens int `mapstructure:"max_tokens" yaml:"max_tokens"`
	// Cache TTL in minutes for analysis results
	CacheTTL int `mapstructure:"cache_ttl" yaml:"cache_ttl"`
}

type OllamaConfig struct {
	Endpoint string `mapstructure:"endpoint" yaml:"endpoint"` // e.g., "http://localhost:11434"
	Model    string `mapstructure:"model" yaml:"model"`       // e.g., "qwen2.5:7b"
}

type OpenAIConfig struct {
	APIKey  string `mapstructure:"api_key" yaml:"api_key"`
	Model   string `mapstructure:"model" yaml:"model"`   // e.g., "gpt-4o"
	BaseURL string `mapstructure:"base_url" yaml:"base_url"` // optional, for proxies
}

type DeepSeekConfig struct {
	APIKey  string `mapstructure:"api_key" yaml:"api_key"`
	Model   string `mapstructure:"model" yaml:"model"` // e.g., "deepseek-chat"
	BaseURL string `mapstructure:"base_url" yaml:"base_url"`
}

type QianWenConfig struct {
	APIKey  string `mapstructure:"api_key" yaml:"api_key"`
	Model   string `mapstructure:"model" yaml:"model"` // e.g., "qwen-turbo"
	BaseURL string `mapstructure:"base_url" yaml:"base_url"`
}

type GeminiConfig struct {
	APIKey  string `mapstructure:"api_key" yaml:"api_key"`
	Model   string `mapstructure:"model" yaml:"model"` // e.g., "gemini-2.0-flash"
	BaseURL string `mapstructure:"base_url" yaml:"base_url"`
}

// CustomConfig for any OpenAI-compatible API endpoint.
type CustomConfig struct {
	APIKey  string `mapstructure:"api_key" yaml:"api_key"`
	Model   string `mapstructure:"model" yaml:"model"`
	BaseURL string `mapstructure:"base_url" yaml:"base_url"`
}

// NotifierConfig defines all notification channel settings.
type NotifierConfig struct {
	Webhook  WebhookNotifierConfig  `mapstructure:"webhook" yaml:"webhook"`
	WeCom    WeComNotifierConfig    `mapstructure:"wecom" yaml:"wecom"`
	DingTalk DingTalkNotifierConfig `mapstructure:"dingtalk" yaml:"dingtalk"`
	Feishu   FeishuNotifierConfig   `mapstructure:"feishu" yaml:"feishu"`
	Slack    SlackNotifierConfig    `mapstructure:"slack" yaml:"slack"`
	Telegram TelegramNotifierConfig `mapstructure:"telegram" yaml:"telegram"`
	Email    EmailNotifierConfig    `mapstructure:"email" yaml:"email"`
}

type WebhookNotifierConfig struct {
	Enabled bool   `mapstructure:"enabled" yaml:"enabled"`
	URL     string `mapstructure:"url" yaml:"url"`
	Secret  string `mapstructure:"secret" yaml:"secret"`
}

type WeComNotifierConfig struct {
	Enabled    bool   `mapstructure:"enabled" yaml:"enabled"`
	WebhookURL string `mapstructure:"webhook_url" yaml:"webhook_url"`
}

type DingTalkNotifierConfig struct {
	Enabled    bool   `mapstructure:"enabled" yaml:"enabled"`
	WebhookURL string `mapstructure:"webhook_url" yaml:"webhook_url"`
	Secret     string `mapstructure:"secret" yaml:"secret"`
}

type FeishuNotifierConfig struct {
	Enabled    bool   `mapstructure:"enabled" yaml:"enabled"`
	WebhookURL string `mapstructure:"webhook_url" yaml:"webhook_url"`
	Secret     string `mapstructure:"secret" yaml:"secret"`
}

type SlackNotifierConfig struct {
	Enabled    bool   `mapstructure:"enabled" yaml:"enabled"`
	WebhookURL string `mapstructure:"webhook_url" yaml:"webhook_url"`
	Channel    string `mapstructure:"channel" yaml:"channel"`
}

type TelegramNotifierConfig struct {
	Enabled bool   `mapstructure:"enabled" yaml:"enabled"`
	Token   string `mapstructure:"token" yaml:"token"`
	ChatID  string `mapstructure:"chat_id" yaml:"chat_id"`
}

type EmailNotifierConfig struct {
	Enabled  bool     `mapstructure:"enabled" yaml:"enabled"`
	Host     string   `mapstructure:"host" yaml:"host"`
	Port     int      `mapstructure:"port" yaml:"port"`
	Username string   `mapstructure:"username" yaml:"username"`
	Password string   `mapstructure:"password" yaml:"password"`
	From     string   `mapstructure:"from" yaml:"from"`
	To       []string `mapstructure:"to" yaml:"to"`
}

// ScannerConfig defines scanning behavior.
type ScannerConfig struct {
	// Scan interval in seconds (default: 300 = 5min)
	IntervalSeconds int `mapstructure:"interval_seconds" yaml:"interval_seconds"`
	// Which analyzers to enable (empty = all)
	EnabledAnalyzers []string `mapstructure:"enabled_analyzers" yaml:"enabled_analyzers"`
	// Whether to use AI enhancement for results
	AIEnhanced bool `mapstructure:"ai_enhanced" yaml:"ai_enhanced"`
}

// ServerConfig defines the web server settings.
type ServerConfig struct {
	Host string `mapstructure:"host" yaml:"host"`
	Port int    `mapstructure:"port" yaml:"port"`
}

// DefaultConfig returns a Config with sensible defaults.
func DefaultConfig() *Config {
	return &Config{
		LogLevel: "info",
		Language: "zh",
		DataDir:  "./data",
		Kubernetes: KubernetesConfig{
			ExcludeNamespaces: []string{"kube-system", "kube-public", "kube-node-lease"},
		},
		Prometheus: PrometheusConfig{
			Enabled:  false,
			Endpoint: "http://prometheus:9090",
		},
		AI: AIConfig{
			Provider:  "ollama",
			MaxTokens: 4096,
			CacheTTL:  30,
			Ollama: OllamaConfig{
				Endpoint: "http://localhost:11434",
				Model:    "qwen2.5:7b",
			},
			OpenAI: OpenAIConfig{
				Model:   "gpt-4o",
				BaseURL: "https://api.openai.com/v1",
			},
			DeepSeek: DeepSeekConfig{
				Model:   "deepseek-chat",
				BaseURL: "https://api.deepseek.com/v1",
			},
			QianWen: QianWenConfig{
				Model:   "qwen-turbo",
				BaseURL: "https://dashscope.aliyuncs.com/compatible-mode/v1",
			},
			Gemini: GeminiConfig{
				Model:   "gemini-2.0-flash",
				BaseURL: "https://generativelanguage.googleapis.com/v1beta",
			},
		},
		Scanner: ScannerConfig{
			IntervalSeconds: 300,
			AIEnhanced:      true,
		},
		Server: ServerConfig{
			Host: "0.0.0.0",
			Port: 9090,
		},
	}
}

// Load reads the config from file and environment variables.
func Load(configPath string) (*Config, error) {
	cfg := DefaultConfig()

	v := viper.New()
	v.SetConfigType("yaml")

	// If a specific config file path is provided
	if configPath != "" {
		v.SetConfigFile(configPath)
	} else {
		// Search in standard locations
		v.SetConfigName("kubevigil")
		v.AddConfigPath(".")
		v.AddConfigPath("$HOME/.kubevigil")
		v.AddConfigPath("/etc/kubevigil")
	}

	// Environment variables override (KUBEVIGIL_AI_PROVIDER, etc.)
	v.SetEnvPrefix("KUBEVIGIL")
	v.AutomaticEnv()

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("failed to read config: %w", err)
		}
		// Config file not found is OK, use defaults
	}

	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// Ensure data directory exists
	if err := os.MkdirAll(cfg.DataDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create data directory %s: %w", cfg.DataDir, err)
	}

	return cfg, nil
}

// GenerateDefault writes a default config file to the given path.
func GenerateDefault(path string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	content := `# KubeVigil Configuration
# Documentation: https://github.com/XR-stb/kubevigil

# General
log_level: info        # debug, info, warn, error
language: zh           # zh (中文) or en (English)
data_dir: ./data       # Data storage directory

# Kubernetes Connection
kubernetes:
  kubeconfig: ""       # Empty = in-cluster or ~/.kube/config
  namespaces: []       # Empty = all namespaces
  exclude_namespaces:
    - kube-system
    - kube-public
    - kube-node-lease

# Prometheus (Optional, for metrics & forecasting)
prometheus:
  enabled: false
  endpoint: "http://prometheus:9090"

# AI Provider Configuration
# Supported: ollama, openai, deepseek, qianwen, gemini, custom
ai:
  provider: ollama     # Active provider
  max_tokens: 4096     # Max tokens per AI call
  cache_ttl: 30        # Cache results for N minutes

  ollama:
    endpoint: "http://localhost:11434"
    model: "qwen2.5:7b"

  openai:
    api_key: ""        # Or set KUBEVIGIL_AI_OPENAI_API_KEY env var
    model: "gpt-4o"
    base_url: "https://api.openai.com/v1"

  deepseek:
    api_key: ""
    model: "deepseek-chat"
    base_url: "https://api.deepseek.com/v1"

  qianwen:
    api_key: ""
    model: "qwen-turbo"
    base_url: "https://dashscope.aliyuncs.com/compatible-mode/v1"

  gemini:
    api_key: ""
    model: "gemini-2.0-flash"
    base_url: "https://generativelanguage.googleapis.com/v1beta"

  custom:
    api_key: ""
    model: ""
    base_url: ""       # Any OpenAI-compatible API endpoint

# Notification Channels
notifiers:
  webhook:
    enabled: false
    url: ""
    secret: ""

  wecom:                # 企业微信
    enabled: false
    webhook_url: ""

  dingtalk:             # 钉钉
    enabled: false
    webhook_url: ""
    secret: ""

  feishu:               # 飞书
    enabled: false
    webhook_url: ""
    secret: ""

  slack:
    enabled: false
    webhook_url: ""
    channel: "#kubevigil"

  telegram:
    enabled: false
    token: ""
    chat_id: ""

  email:
    enabled: false
    host: ""
    port: 587
    username: ""
    password: ""
    from: ""
    to: []

# Scanner Settings
scanner:
  interval_seconds: 300  # Scan every 5 minutes
  enabled_analyzers: []  # Empty = all analyzers
  ai_enhanced: true      # Use AI to enhance diagnosis results

# Web Dashboard
server:
  host: "0.0.0.0"
  port: 9090
`
	return os.WriteFile(path, []byte(content), 0644)
}
