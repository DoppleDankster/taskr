// Package version exposes values to fill in data for the version command
// the data is expected to come from LDFlags
package version

import "runtime"

var (
	GitHash string
	GitTag  string
	User    string
	Date    string
	OS      string = runtime.GOOS
	Arch    string = runtime.GOARCH
)
