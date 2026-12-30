package config

import (
	"fmt"
	"net"
	"net/url"
	"strconv"
)

type DatabaseConfig struct {
	Host     string
	Port     int
	Name     string
	User     string
	Password string
	SSLMode  string
}

func (c DatabaseConfig) DSN() string {
	u := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(c.User, c.Password),
		Host:   net.JoinHostPort(c.Host, strconv.Itoa(c.Port)),
		Path:   c.Name,
	}
	query := url.Values{}
	query.Set("sslmode", c.SSLMode)
	u.RawQuery = query.Encode()
	return u.String()
}

func (c DatabaseConfig) validate(appEnv string) error {
	if c.Host == "" {
		return fmt.Errorf("DB_HOST is required")
	}
	if c.Port <= 0 {
		return fmt.Errorf("DB_PORT must be greater than zero")
	}
	if c.Name == "" {
		return fmt.Errorf("DB_NAME is required")
	}
	if c.User == "" {
		return fmt.Errorf("DB_USER is required")
	}
	if c.SSLMode == "" {
		return fmt.Errorf("DB_SSL_MODE is required")
	}
	if appEnv == "production" && c.SSLMode == "disable" {
		return fmt.Errorf("DB_SSL_MODE must enable TLS in production")
	}
	return nil
}
