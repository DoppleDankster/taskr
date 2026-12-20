package main

import (
	"runtime"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/table"
	"github.com/doppledankster/taskr/internal/version"
	"github.com/spf13/cobra"
)

func VersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "print build info",
		Run:   printBuildInfo,
	}
}

func printBuildInfo(cmd *cobra.Command, args []string) {
	header := lipgloss.NewStyle().
		Bold(true).
		Foreground(accentBlue).
		Padding(0, 1).
		Align(lipgloss.Center)
	cell := lipgloss.NewStyle().Padding(0, 1).Align(lipgloss.Center)

	t := table.New().
		Border(lipgloss.RoundedBorder()).
		BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Color("240"))).
		StyleFunc(func(row, col int) lipgloss.Style {
			if row == table.HeaderRow {
				return header
			}
			return cell
		}).
		Headers("Key", "Value").
		Row("OS", runtime.GOOS).
		Row("Arch", runtime.GOARCH).
		Row("Version", version.GitTag).
		Row("Commit Hash", version.GitHash).
		Row("Build User", version.User).
		Row("Build Date", version.Date)
	lipgloss.Fprintln(cmd.OutOrStdout(), t)
}
