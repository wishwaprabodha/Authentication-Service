package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"gopkg.in/yaml.v3"
)

type AppConfig struct {
	AppName        string         `yaml:"app_name"`
	Version        string         `yaml:"version"`
	FrontendHost   string         `yaml:"frontend_host"`
	UptraceDsn     string         `yaml:"uptrace_dsn"`
	Environment    string         `yaml:"environment"`
	Port           string         `yaml:"port"`
	Host           string         `yaml:"host"`
	LogLevel       string         `yaml:"log_level"`
	MySQL          MySQLConfig    `yaml:"mysql"`
	MongoDB        MongoDBConfig  `yaml:"mongodb"`
	Redis          RedisConfig    `yaml:"redis"`
	RabbitMQ       RabbitMQConfig `yaml:"rabbitmq"`
	JWT            JWTConfig      `yaml:"jwt"`
	SendgridConfig SendgridConfig `yaml:"sendgrid"`
	SSOConfig      SSOConfig      `yaml:"sso"`
}

type MySQLConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	Name     string `yaml:"name"`
}

type MongoDBConfig struct {
	Uri      string `yaml:"uri"`
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	Database string `yaml:"database"`
}

type RedisConfig struct {
	Host          string `yaml:"host"`
	Port          string `yaml:"port"`
	Password      string `yaml:"password"`
	Username      string `yaml:"username"`
	DB            int    `yaml:"db"`
	SocketTimeout int    `yaml:"socket_timeout"`
	TTL           int    `yaml:"ttl"`
}

type RabbitMQConfig struct {
	Host       string            `yaml:"host"`
	Port       int               `yaml:"port"`
	User       string            `yaml:"user"`
	Password   string            `yaml:"password"`
	Name       string            `yaml:"name"`
	VHost      string            `yaml:"vhost"`
	Exchanges  []ExchangeConfig  `yaml:"exchanges"`
	Consumers  []ConsumerConfig  `yaml:"consumers"`
	Publishers []PublisherConfig `yaml:"publishers"`
}

type ExchangeConfig struct {
	Name       string                 `yaml:"name"`
	Type       string                 `yaml:"type"`
	Durable    bool                   `yaml:"durable"`
	AutoDelete bool                   `yaml:"auto_delete"`
	Internal   bool                   `yaml:"util"`
	Arguments  map[string]interface{} `yaml:"arguments"`
}

type ConsumerConfig struct {
	Tag          string `yaml:"tag"`
	Exchange     string `yaml:"exchange"`
	ExchangeType string `yaml:"exchange_type"`
	Queue        string `yaml:"queue"`
	RoutingKey   string `yaml:"routing_key"`
	Prefetch     int    `yaml:"prefetch"`
	AutoAck      bool   `yaml:"auto_ack"`
	AutoDelete   bool   `yaml:"auto_delete"`
	Durable      bool   `yaml:"durable"`
	Enable       bool   `yaml:"enable"`
	Retry        Retry  `yaml:"retry"`
}

type Retry struct {
	Enable      bool   `yaml:"enable"`
	Exchange    string `yaml:"exchange"`
	MaxAttempts int    `yaml:"max_attempts"`
	Delay       int    `yaml:"delay"` // in ms
}

type PublisherConfig struct {
	Tag        string `yaml:"tag"`
	Exchange   string `yaml:"exchange"`
	Kind       string `yaml:"kind"` // Same as ExchangeType in consumer
	RoutingKey string `yaml:"routing_key"`
	Durable    bool   `yaml:"durable"`
	Enable     bool   `yaml:"enable"`
}

type JWTConfig struct {
	Secret     string `yaml:"secret"`
	Algorithm  string `yaml:"algorithm"`
	Expiration int    `yaml:"expiration"` // in seconds
}

type SendgridConfig struct {
	ApiKey      string `yaml:"api_key"`
	SenderName  string `yaml:"sender_name"`
	SenderEmail string `yaml:"sender_email"`
	SenderId    int64  `yaml:"sender_id"`
}

type SSOConfig struct {
	Google      SSOProviderConfig `yaml:"google"`
	Auth0       SSOProviderConfig `yaml:"auth0"`
	FrontendURL string            `yaml:"frontend_url"`
	StateSecret string            `yaml:"state_secret"`
}
type SSOProviderConfig struct {
	ClientID     string `yaml:"client_id"`
	ClientSecret string `yaml:"client_secret"`
	RedirectURL  string `yaml:"redirect_url"`
	Domain       string `yaml:"domain"` // For Auth0
}

// LoadConfig loads the configuration from the specified file path
func LoadConfig() (*AppConfig, error) {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		fmt.Println("Warning: .env file not found, using system environment variables")
	}

	currentDir, err := os.Getwd()
	if err != nil {
		fmt.Println("Error getting current directory:", err)
		return nil, err
	}

	// Read config.yml instead of config_local.yml
	filePath := currentDir + "/internal/config/config.yml"
	yamlFile, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file %s: %w", filePath, err)
	}

	// Expand environment variables in the YAML content
	var cfg AppConfig
	contentWithEnvVars := os.ExpandEnv(string(yamlFile))
	if err := yaml.Unmarshal([]byte(contentWithEnvVars), &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file %s: %w", filePath, err)
	}

	return &cfg, nil
}
