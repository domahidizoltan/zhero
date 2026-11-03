package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/viper"
)

const (
	defaultThumbnailWidth  = 360
	defaultThumbnailHeight = 180
)

type (
	Config struct {
		Env    EnvConfig    `mapstructure:"env"`
		Log    LogConfig    `mapstructure:"log"`
		DB     DBConfig     `mapstructure:"database"`
		App    AppConfig    `mapstructure:"app"`
		Admin  AdminConfig  `mapstructure:"admin"`
		Public PublicConfig `mapstructure:"public"`
	}

	EnvConfig struct {
		Platform     string `mapstructure:"platform"`
		AbsolutePath string
	}

	LogConfig struct {
		Format string `mapstructure:"format"`
		Level  string `mapstructure:"level"`
		Color  bool   `mapstructure:"color"`
	}

	DBConfig struct {
		SQLite SQLiteConfig `mapstructure:"sqlite"`
	}

	AppConfig struct {
		Pagination struct {
			Jump            uint `mapstructure:"jump"`
			DefaultPageSize uint `mapstructure:"defaultPageSize"`
		} `mapstructure:"pagination"`
	}

	SQLiteConfig struct {
		File string `mapstructure:"file"`
	}

	AdminConfig struct {
		Server  ServerConfig  `mapstructure:"server"`
		RDF     RdfConfig     `mapstructure:"rdf"`
		Uploads UploadsConfig `mapstructure:"uploads"`
	}

	size struct {
		Width, Height int
	}
	UploadsConfig struct {
		ThumbnailSize       string   `mapstructure:"thumbnailSize"`
		SupportedFileTypes  []string `mapstructure:"supportedFileTypes"`
		SupportedImageTypes []string `mapstructure:"supportedImageTypes"`
	}

	PublicConfig struct {
		Server ServerConfig `mapstructure:"server"`
	}

	ServerConfig struct {
		Port int `mapstructure:"port"`
	}

	RdfConfig struct {
		File   string `mapstructure:"file"`
		Source string `mapstructure:"source"`
	}
)

func LoadConfig(absolutePath string) (*Config, error) {
	viper.SetConfigFile(absolutePath + "config.yaml")
	viper.SetConfigType("yaml")

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// Override ports from environment if set
	if adminPort := os.Getenv("ZHERO_ADMIN_PORT"); adminPort != "" {
		if p, err := strconv.Atoi(adminPort); err == nil && p > 0 {
			cfg.Admin.Server.Port = p
		}
	}
	if publicPort := os.Getenv("ZHERO_PUBLIC_PORT"); publicPort != "" {
		if p, err := strconv.Atoi(publicPort); err == nil && p > 0 {
			cfg.Public.Server.Port = p
		}
	}

	cfg.Env.AbsolutePath = absolutePath
	return &cfg, nil
}

func (u UploadsConfig) GetThumbnailSize() (size, error) {
	wS, hS, found := strings.Cut(strings.ToLower(u.ThumbnailSize), "x")
	if !found {
		return size{
			Width:  defaultThumbnailWidth,
			Height: defaultThumbnailHeight,
		}, fmt.Errorf("invalid thumbnail_size format: %s, expected WxH", u.ThumbnailSize)
	}

	w, err := strconv.Atoi(wS)
	if err != nil {
		return size{}, fmt.Errorf("invalid thumbnail width: %w", err)
	}

	h, err := strconv.Atoi(hS)
	if err != nil {
		return size{}, fmt.Errorf("invalid thumbnail height: %w", err)
	}

	return size{Width: w, Height: h}, nil
}
