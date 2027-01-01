package main

import "runtime/debug"

// version is set by release builds with -ldflags "-X main.version=vX.Y.Z".
var version string

// buildVersion falls back to the module version, which `go install ...@vX.Y.Z` records.
func buildVersion() string {
	if version != "" {
		return version
	}
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" {
		return bi.Main.Version
	}
	return "(devel)"
}
