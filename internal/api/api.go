// Package api ses up the webservice
package api

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

// Domain is an interface for adding routes to the gin router
type Domain interface {
	AddRoutes(r gin.IRouter)
}

// API holds the necessary data to start the webservice
type API struct {
	router *gin.Engine
	addr   string
}

// New returns a API from a API config
func New(c Config) API {
	r := gin.New()
	a := API{router: r, addr: c.Addr()}
	a.WithMiddleware(gin.Recovery(), gin.Logger())
	return a
}

// Start runs the webserver.
func (a API) Start(ctx context.Context) error {
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	srv := &http.Server{
		Addr:              a.addr,
		Handler:           a.router,
		ReadHeaderTimeout: 5 * time.Second,
	}
	errCH := make(chan error, 1)
	go func() {
		errCH <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCH:
		if err != nil {
			return err
		}
	case <-ctx.Done():
		log.Printf("shutdown received, draining connections")
		exitCtx, cancel := context.WithTimeout(ctx, time.Second*5)
		defer cancel()
		return srv.Shutdown(exitCtx)
	}
	return nil
}

// WithDomains adds API routes using the Domain interface
// Order is kept
func (a API) WithDomains(d ...Domain) API {
	for _, domain := range d {
		domain.AddRoutes(a.router)
	}
	return a
}

// WithMiddleware adds middleware to a rounter
// Order is kept with the middleware chain passed
func (a API) WithMiddleware(m ...gin.HandlerFunc) API {
	for _, middleware := range m {
		a.router.Use(middleware)
	}
	return a
}
