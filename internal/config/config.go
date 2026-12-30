package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

const defaultConfigFile = "config.yaml"

type Config struct {
	AI           AIConfig       `yaml:"-"`
	StudyEnabled bool           `yaml:"study_enabled"`
	Server       ServerConfig   `yaml:"server"`
	Database     DatabaseConfig `yaml:"database"`
	Storage      StorageConfig  `yaml:"storage"`
	Web          WebConfig      `yaml:"web"`
	Log          LogConfig      `yaml:"log"`
}

type AIConfig struct {
	Endpoint string
	Model    string
	Token    string `json:"-"`
}
type ServerConfig struct {
	Host           string   `yaml:"host"`
	Port           int      `yaml:"port"`
	TrustedProxies []string `yaml:"trusted_proxies"`
	CORSOrigins    []string `yaml:"cors_origins"`
}

type DatabaseConfig struct {
	Driver string `yaml:"driver"`
	DSN    string `yaml:"dsn"`
}

type StorageConfig struct {
	UploadDir string `yaml:"upload_dir"`
}

type WebConfig struct {
	DistDir string `yaml:"dist_dir"`
}

type LogConfig struct {
	Level string `yaml:"level"`
}

func Default() Config {
	return Config{
		StudyEnabled: true,
		Server:       ServerConfig{Host: "0.0.0.0", Port: 8080, CORSOrigins: []string{"http://localhost:5173"}},
		Database:     DatabaseConfig{Driver: "sqlite", DSN: "./data/learnloop.db"},
		Storage:      StorageConfig{UploadDir: "./data/uploads"},
		Web:          WebConfig{DistDir: "./web/dist"},
		Log:          LogConfig{Level: "info"},
	}
}

func Load() (Config, error) {
	cfg := Default()
	configFile := os.Getenv("LEARNLOOP_CONFIG_FILE")
	if configFile == "" {
		configFile = defaultConfigFile
	}
	if err := loadFile(configFile, &cfg); err != nil {
		return Config{}, err
	}
	if err := overrideFromEnv(&cfg); err != nil {
		return Config{}, err
	}
	if err := validate(cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func loadFile(name string, cfg *Config) error {
	contents, err := os.ReadFile(name)
	if os.IsNotExist(err) && name == defaultConfigFile {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read config file %q: %w", name, err)
	}
	if err := yaml.Unmarshal(contents, cfg); err != nil {
		return fmt.Errorf("parse config file %q: %w", name, err)
	}
	return nil
}

func overrideFromEnv(cfg *Config) error {
	setString("LEARNLOOP_AI_ENDPOINT", &cfg.AI.Endpoint)
	setString("LEARNLOOP_AI_MODEL", &cfg.AI.Model)
	setString("LEARNLOOP_AI_TOKEN", &cfg.AI.Token)
	if raw := os.Getenv("LEARNLOOP_STUDY_ENABLED"); raw != "" {
		enabled, err := strconv.ParseBool(raw)
		if err != nil {
			return fmt.Errorf("LEARNLOOP_STUDY_ENABLED: %w", err)
		}
		cfg.StudyEnabled = enabled
	}
	setString("LEARNLOOP_SERVER_HOST", &cfg.Server.Host)
	if err := setInt("LEARNLOOP_SERVER_PORT", &cfg.Server.Port); err != nil {
		return err
	}
	setString("LEARNLOOP_DATABASE_DRIVER", &cfg.Database.Driver)
	setString("LEARNLOOP_DATABASE_DSN", &cfg.Database.DSN)
	setString("LEARNLOOP_STORAGE_UPLOAD_DIR", &cfg.Storage.UploadDir)
	setString("LEARNLOOP_WEB_DIST_DIR", &cfg.Web.DistDir)
	setString("LEARNLOOP_LOG_LEVEL", &cfg.Log.Level)
	setCSV("LEARNLOOP_SERVER_CORS_ORIGINS", &cfg.Server.CORSOrigins)
	setCSV("LEARNLOOP_SERVER_TRUSTED_PROXIES", &cfg.Server.TrustedProxies)
	return nil
}

func setString(name string, target *string) {
	if value, ok := os.LookupEnv(name); ok {
		*target = value
	}
}

func setInt(name string, target *int) error {
	if value, ok := os.LookupEnv(name); ok {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("parse %s: %w", name, err)
		}
		*target = parsed
	}
	return nil
}

func setCSV(name string, target *[]string) {
	if value, ok := os.LookupEnv(name); ok {
		if value == "" {
			*target = nil
			return
		}
		*target = strings.Split(value, ",")
	}
}

func validate(cfg Config) error {
	if cfg.AI.Endpoint != "" {
		u, err := url.Parse(cfg.AI.Endpoint)
		if err != nil || u.User != nil || u.Hostname() == "" || cfg.AI.Model == "" {
			return fmt.Errorf("set LEARNLOOP_AI_ENDPOINT and LEARNLOOP_AI_MODEL together")
		}
		local := u.Hostname() == "localhost" || net.ParseIP(u.Hostname()).IsLoopback()
		if u.Scheme != "https" && (u.Scheme != "http" || !local) {
			return fmt.Errorf("AI endpoint must use HTTPS or local HTTP")
		}
	}
	if cfg.Server.Port < 1 || cfg.Server.Port > 65535 {
		return fmt.Errorf("server port must be between 1 and 65535")
	}
	if cfg.Database.Driver == "" || cfg.Database.DSN == "" {
		return fmt.Errorf("database driver and dsn are required")
	}
	if cfg.Storage.UploadDir == "" || cfg.Web.DistDir == "" {
		return fmt.Errorf("storage upload_dir and web dist_dir are required")
	}
	return nil
}
