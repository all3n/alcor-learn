// Package buildinfo exposes version metadata injected at link time via -ldflags.
package buildinfo

import "runtime"

// Overridden at build time, e.g.
//
//	-X github.com/all3n/alcor-learn/server/internal/buildinfo.Version=v1.0.0
var (
	Version   = "dev"
	Commit    = "none"
	BuildTime = "unknown"
)

// Info is the serialisable view of the build metadata.
type Info struct {
	Version   string `json:"version"`
	Commit    string `json:"commit"`
	BuildTime string `json:"build_time"`
	GoVersion string `json:"go_version"`
}

// Get returns the current build metadata.
func Get() Info {
	return Info{Version: Version, Commit: Commit, BuildTime: BuildTime, GoVersion: runtime.Version()}
}
