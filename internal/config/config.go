// Package config holds the global configuration of the app
// it's a central struct holding sub config structs and
// bindings to load it from env/flag/config
package config

import (
	"errors"

	"github.com/doppledankster/taskr/internal/api"
	"github.com/doppledankster/taskr/internal/store"
)

type config interface {
	Validate() error
}

type Config struct {
	API      api.Config
	Database store.Config
}

func (c Config) Validate() error {
	var errs []error
	if err := c.API.Validate(); err != nil {
		errs = append(errs, err)
	}
	if err := c.Database.Validate(); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}
