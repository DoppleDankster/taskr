package main

import (
	"charm.land/fang/v2"
	"charm.land/lipgloss/v2"
)

// Blue accents shared by fang's help output and our own lipgloss output.
var (
	accentBlue   = lipgloss.Color("#4F8EF7")
	commandLight = lipgloss.Color("#1D5FD1")
	commandDark  = lipgloss.Color("#7AB8FF")
)

// blueColorScheme keeps fang's defaults but swaps the pink/purple accents for blue.
func blueColorScheme(c lipgloss.LightDarkFunc) fang.ColorScheme {
	cs := fang.DefaultColorScheme(c)
	cs.Title = accentBlue
	cs.Command = c(commandLight, commandDark)
	return cs
}
