// Package version holds the build version, set with -ldflags -X.
package version

var tag = "dev"

// String returns the build version ("dev" for local builds).
func String() string { return tag }
