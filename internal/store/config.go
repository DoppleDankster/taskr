package store

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
)

type Config struct {
	Hostname string `mapstructure:"hostname"`
	Port     int    `mapstructure:"port"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	Database string `mapstructure:"database"`
	UseSSL   bool   `mapstructure:"use_ssl"`
}

func (c *Config) Validate() error {
	var err []error

	if c.Hostname == "" {
		err = append(err, fmt.Errorf("empty hostname provided"))
	}
	if c.Port == 0 {
		err = append(err, fmt.Errorf("empty post provided"))
	}
	if c.Username == "" {
		err = append(err, fmt.Errorf("empty username provided"))
	}
	if c.Password == "" {
		err = append(err, fmt.Errorf("empty password provided"))
	}
	if c.Database == "" {
		err = append(err, fmt.Errorf("empty database provided"))
	}
	return errors.Join(err...)
}

// DSN returns the formatted query string
func (c *Config) DSN() string {
	sslMode := "disable"
	if c.UseSSL {
		sslMode = "require"
	}
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(c.Username, c.Password),
		Host:     net.JoinHostPort(c.Hostname, strconv.Itoa(c.Port)),
		Path:     c.Database,
		RawQuery: url.Values{"sslmode": {sslMode}}.Encode(),
	}
	return u.String()
}
