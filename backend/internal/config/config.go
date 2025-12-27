package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

type Config struct {
	Server     ServerConfig
	Database   DatabaseConfig
	Encryption EncryptionConfig
	JWT        JWTConfig
	LLM        LLMConfig
	OCR        OCRConfig
	Logging    LoggingConfig
}

type ServerConfig struct {
	Port string
	Mode string
	CORS CORSConfig
}

type CORSConfig struct {
	AllowedOrigins []string
	AllowedMethods []string
	AllowedHeaders []string
}

type DatabaseConfig struct {
	Type       string
	SQLitePath string
}

type EncryptionConfig struct {
	MasterKey string
}

type JWTConfig struct {
	Secret            string
	ExpiresIn         string
	RefreshExpiresIn  string
}

type LLMConfig struct {
	Provider   string
	APIKey     string
	Model      string
	MaxTokens  int
	Timeout    string
}

type OCRConfig struct {
	Provider  string
	Tesseract TesseractConfig
	Aliyun    AliyunConfig
}

type TesseractConfig struct {
	Lang string
	PSM  int
}

type AliyunConfig struct {
	AccessKeyID     string
	AccessKeySecret string
	Region          string
}

type LoggingConfig struct {
	Level      string
	File       string
	MaxSize    int
	MaxBackups int
	MaxAge     int
}

var AppConfig *Config

// LoadConfig loads configuration from config.yaml and environment variables
func LoadConfig() (*Config, error) {
	// Load .env file if exists
	_ = godotenv.Load()

	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./backend")

	// Enable environment variable override
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// Override with environment variables
	if port := os.Getenv("SERVER_PORT"); port != "" {
		config.Server.Port = port
	}
	if mode := os.Getenv("GIN_MODE"); mode != "" {
		config.Server.Mode = mode
	}
	if dbType := os.Getenv("DATABASE_TYPE"); dbType != "" {
		config.Database.Type = dbType
	}
	if sqlitePath := os.Getenv("SQLITE_PATH"); sqlitePath != "" {
		config.Database.SQLitePath = sqlitePath
	}
	if masterKey := os.Getenv("ENCRYPTION_MASTER_KEY"); masterKey != "" {
		config.Encryption.MasterKey = masterKey
	}
	if jwtSecret := os.Getenv("JWT_SECRET"); jwtSecret != "" {
		config.JWT.Secret = jwtSecret
	}
	if apiKey := os.Getenv("ANTHROPIC_API_KEY"); apiKey != "" {
		config.LLM.APIKey = apiKey
	}

	AppConfig = &config
	return &config, nil
}

// GetConfig returns the loaded configuration
func GetConfig() *Config {
	return AppConfig
}
