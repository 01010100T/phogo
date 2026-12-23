package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"

	"github.com/spf13/viper"
)

type Config struct {
	Port       int
	DBHost     string
	DBPort     int
	DBName     string
	DBUser     string
	DBPassword string
	DBSSLMode  string
}

func Load() (Config, error) {
	v := viper.New()
	v.SetConfigFile(".env")

	if err := v.ReadInConfig(); err != nil {
		return Config{}, fmt.Errorf("read the configuration: %w", err)
	}

	cfg := Config{
		Port:       v.GetInt("APP_PORT"),
		DBHost:     v.GetString("DB_HOST"),
		DBPort:     v.GetInt("DB_PORT"),
		DBName:     v.GetString("DB_NAME"),
		DBUser:     v.GetString("DB_USER"),
		DBPassword: v.GetString("DB_PASSWORD"),
		DBSSLMode:  v.GetString("DB_SSL_MODE"),
	}

	if cfg.Port == 0 {
		return Config{}, errors.New("APP_PORT not found")
	}
	if cfg.DBHost == "" {
		return Config{}, errors.New("DB_HOST not found")
	}
	if cfg.DBPort == 0 {
		return Config{}, errors.New("DB_PORT not found")
	}
	if cfg.DBName == "" {
		return Config{}, errors.New("DB_NAME not found")
	}
	if cfg.DBUser == "" {
		return Config{}, errors.New("DB_USER not found")
	}
	if cfg.DBPassword == "" {
		return Config{}, errors.New("DB_PASSWORD not found")
	}
	if cfg.DBSSLMode == "" {
		return Config{}, errors.New("DB_SSL_MODE not found")
	}

	return cfg, nil
}

func (c Config) DatabaseDSN() string {
	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(c.DBUser, c.DBPassword),
		Host:   net.JoinHostPort(c.DBHost, strconv.Itoa(c.DBPort)),
		Path:   "/" + c.DBName,
	}

	query := u.Query()
	query.Set("sslmode", c.DBSSLMode)
	u.RawQuery = query.Encode()

	return u.String()
}
