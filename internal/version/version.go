// Package version holds the build identity of Pomi, set at link time.
package version

import "fmt"

// Set at link time with -ldflags "-X github.com/sboy99/pomi/internal/version.Version=...".
var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

const defaultVersion = "dev"

// String returns the one-line version text: "pomi dev" for a default build,
// "pomi v0.1.0 (abc1234, 2026-12-21)" for a release build.
func String() string {
	if Version == defaultVersion {
		return "pomi " + Version
	}
	return fmt.Sprintf("pomi %s (%s, %s)", Version, Commit, Date)
}
