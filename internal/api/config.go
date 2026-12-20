package api

import (
	"errors"
	"net"
	"strconv"
)

var (
	ErrEmptyHost   = errors.New("empty hostname provided")
	ErrInvalidPort = errors.New("invalid port value")
)

type Config struct {
	Hostname       string
	Port           int
	Authentication bool
}

// Addr returns  the host and port in HOST:PORT format
func (c Config) Addr() string {
	return net.JoinHostPort(c.Hostname, strconv.Itoa(c.Port))
}

// Validate returns an error if a config field is invalid
func (c Config) Validate() error {
	if c.Hostname == "" {
		return ErrEmptyHost
	}
	if c.Port < 1 || c.Port > 65535 {
		return ErrInvalidPort
	}
	return nil
}
