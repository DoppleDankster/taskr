package main

import (
	"context"
	"os/signal"
	"syscall"

	"github.com/doppledankster/taskr/internal/api"
	"github.com/doppledankster/taskr/internal/config"
	"github.com/doppledankster/taskr/internal/store"
	"github.com/doppledankster/taskr/pkg/task"
	"github.com/spf13/cobra"
)

func ServeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
		Short: "start the webservice",
		RunE:  serve,
	}
}

func serve(cmd *cobra.Command, args []string) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	c := fakeInitConfig()
	store, err := store.Open(ctx, c.Database.DSN())
	if err != nil {
		return err
	}

	api := api.New(c.API)

	// TODO init all domains
	taskDomain := initTaskDomain(ctx, store)

	api.WithDomains(taskDomain)

	return api.Start(ctx)
}

// TODO load from config/flag/env
func fakeInitConfig() config.Config {
	apiConfig := api.Config{
		Hostname: "0.0.0.0",
		Port:     8080,
	}

	dbConfig := store.Config{
		Hostname: "localhost",
		Port:     5432,
		Database: "taskr",
		Username: "user",
		Password: "password",
	}
	return config.Config{
		API:      apiConfig,
		Database: dbConfig,
	}
}

func initTaskDomain(ctx context.Context, db store.DBTX) task.Handler {
	database := task.NewStore(db)
	service := task.NewService(database)
	return task.NewHandler(service)
}
