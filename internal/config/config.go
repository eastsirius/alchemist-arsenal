package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const (
	ModeStandalone = "standalone"
	ModeFnOS       = "fnos"
)

// S3Config 描述 S3 兼容对象存储的配置。
type S3Config struct {
	Endpoint  string `yaml:"endpoint"`
	Region    string `yaml:"region"`
	Bucket    string `yaml:"bucket"`
	AccessKey string `yaml:"access_key"`
	SecretKey string `yaml:"secret_key"`
	UseSSL    bool   `yaml:"use_ssl"`
}

// Config 是应用运行配置。环境变量优先于配置文件，配置文件优先于默认值。
type Config struct {
	Version            string        `yaml:"-"`
	AppMode            string        `yaml:"app_mode"`
	HTTPAddr           string        `yaml:"http_addr"`
	AppSocket          string        `yaml:"app_socket"`
	DataDir            string        `yaml:"data_dir"`
	DBDriver           string        `yaml:"db_driver"`
	DBPath             string        `yaml:"db_path"`
	DBDSN              string        `yaml:"db_dsn"`
	ObjectStore        string        `yaml:"object_store"`
	ObjectLocal        string        `yaml:"object_local_dir"`
	S3                 S3Config      `yaml:"s3"`
	SessionTTL         time.Duration `yaml:"session_ttl"`
	CookieSecure       bool          `yaml:"cookie_secure"`
	LogLevel           string        `yaml:"log_level"`
	LogFormat          string        `yaml:"log_format"`
	I18nDefault        string        `yaml:"i18n_default"`
	ServerName         string        `yaml:"server_name"`
	AppReleaseURL      string        `yaml:"app_release_url"`
	CORSAllowedOrigins []string      `yaml:"cors_allowed_origins"`
	DevFnOSHTTP        string        `yaml:"dev_fnos_http_addr"`
}

// Defaults 返回默认配置。
func Defaults() Config {
	dataDir := env("DATA_DIR", "/data")
	return Config{
		AppMode:            ModeStandalone,
		HTTPAddr:           ":8080",
		AppSocket:          "/run/arsenal/app.sock",
		DataDir:            dataDir,
		DBDriver:           "sqlite",
		DBPath:             filepath.Join(dataDir, "db", "arsenal.db"),
		ObjectStore:        "local",
		ObjectLocal:        filepath.Join(dataDir, "objects"),
		SessionTTL:         168 * time.Hour,
		LogLevel:           "info",
		LogFormat:          "json",
		I18nDefault:        "zh-CN",
		ServerName:         "炼金术士的军火库",
		AppReleaseURL:      "https://github.com/eastsirius/alchemist-arsenal/releases/latest",
		CORSAllowedOrigins: []string{"https://localhost", "http://localhost", "capacitor://localhost"},
	}
}

// Load 加载配置。version 由构建注入。
func Load(version string) (Config, error) {
	cfg := Defaults()
	cfg.Version = version

	if path := os.Getenv("ARSENAL_CONFIG"); path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			return cfg, fmt.Errorf("读取配置文件失败: %w", err)
		}
		if err := yaml.Unmarshal(raw, &cfg); err != nil {
			return cfg, fmt.Errorf("解析配置文件失败: %w", err)
		}
	}

	applyEnv(&cfg)
	if cfg.DBPath == "" {
		cfg.DBPath = filepath.Join(cfg.DataDir, "db", "arsenal.db")
	}
	if cfg.ObjectLocal == "" {
		cfg.ObjectLocal = filepath.Join(cfg.DataDir, "objects")
	}
	if cfg.Version == "" {
		cfg.Version = "dev"
	}
	if err := cfg.Validate(); err != nil {
		return cfg, err
	}
	return cfg, nil
}

// Validate 校验配置。
func (c Config) Validate() error {
	switch c.AppMode {
	case ModeStandalone, ModeFnOS:
	default:
		return fmt.Errorf("APP_MODE 无效: %q，只能是 %s 或 %s", c.AppMode, ModeStandalone, ModeFnOS)
	}
	switch c.DBDriver {
	case "sqlite":
		if c.DBPath == "" {
			return fmt.Errorf("SQLite 模式必须配置 DB_PATH")
		}
	case "postgres":
		if c.DBDSN == "" {
			return fmt.Errorf("PostgreSQL 模式必须配置 DB_DSN")
		}
	default:
		return fmt.Errorf("DB_DRIVER 无效: %q，只能是 sqlite 或 postgres", c.DBDriver)
	}
	switch c.ObjectStore {
	case "local":
		if c.ObjectLocal == "" {
			return fmt.Errorf("本地对象存储模式必须配置 OBJECT_LOCAL_DIR")
		}
	case "s3":
		if c.S3.Endpoint == "" || c.S3.Bucket == "" || c.S3.AccessKey == "" || c.S3.SecretKey == "" {
			return fmt.Errorf("S3 模式必须配置 S3_ENDPOINT、S3_BUCKET、S3_ACCESS_KEY、S3_SECRET_KEY")
		}
	default:
		return fmt.Errorf("OBJECT_STORE 无效: %q，只能是 local 或 s3", c.ObjectStore)
	}
	if c.SessionTTL <= 0 {
		return fmt.Errorf("SESSION_TTL 必须大于 0")
	}
	if c.I18nDefault == "" {
		return fmt.Errorf("I18N_DEFAULT 不能为空")
	}
	if strings.TrimSpace(c.ServerName) == "" {
		return fmt.Errorf("SERVER_NAME 不能为空")
	}
	return nil
}

func applyEnv(c *Config) {
	setString(&c.AppMode, "APP_MODE")
	setString(&c.HTTPAddr, "HTTP_ADDR")
	setString(&c.AppSocket, "APP_SOCKET")
	setString(&c.DataDir, "DATA_DIR")
	setString(&c.DBDriver, "DB_DRIVER")
	setString(&c.DBPath, "DB_PATH")
	setString(&c.DBDSN, "DB_DSN")
	setString(&c.ObjectStore, "OBJECT_STORE")
	setString(&c.ObjectLocal, "OBJECT_LOCAL_DIR")
	setString(&c.S3.Endpoint, "S3_ENDPOINT")
	setString(&c.S3.Region, "S3_REGION")
	setString(&c.S3.Bucket, "S3_BUCKET")
	setString(&c.S3.AccessKey, "S3_ACCESS_KEY")
	setString(&c.S3.SecretKey, "S3_SECRET_KEY")
	setString(&c.LogLevel, "LOG_LEVEL")
	setString(&c.LogFormat, "LOG_FORMAT")
	setString(&c.I18nDefault, "I18N_DEFAULT")
	setString(&c.ServerName, "SERVER_NAME")
	setString(&c.AppReleaseURL, "APP_RELEASE_URL")
	setStringList(&c.CORSAllowedOrigins, "CORS_ALLOWED_ORIGINS")
	setString(&c.DevFnOSHTTP, "DEV_FNOS_HTTP_ADDR")
	setBool(&c.S3.UseSSL, "S3_USE_SSL")
	setBool(&c.CookieSecure, "COOKIE_SECURE")
	if v := os.Getenv("SESSION_TTL"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			c.SessionTTL = d
		}
	}
}

func setString(dst *string, key string) {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		*dst = v
	}
}

func setStringList(dst *[]string, key string) {
	v, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(v) == "" {
		return
	}
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	if len(out) > 0 {
		*dst = out
	}
}

func setBool(dst *bool, key string) {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			*dst = b
		}
	}
}

func env(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}
