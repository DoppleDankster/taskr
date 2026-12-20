package main

import (
	"context"
	"os"

	"charm.land/fang/v2"
	"github.com/doppledankster/taskr/internal/version"
	"github.com/spf13/cobra"
)

func main() {
	if err := fang.Execute(
		context.Background(),
		RootCmd(),
		fang.WithVersion(version.GitTag),
		fang.WithCommit(version.GitHash),
		fang.WithColorSchemeFunc(blueColorScheme),
	); err != nil {
		os.Exit(1)
	}
}

func RootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "taskr",
		Short: "todolist CLI",
	}

	cmd.AddCommand(ServeCmd())
	cmd.AddCommand(VersionCmd())
	return cmd
}
