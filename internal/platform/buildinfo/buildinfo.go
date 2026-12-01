// Package buildinfo names the running build: the git commit it was built
// from. It is the release Sentry groups errors by and the startup log shows.
package buildinfo

import "runtime/debug"

// Revision is the first 12 hex digits of the commit, with "-dirty" when the
// working tree had changes, or "unknown" when the build carries no VCS stamp.
func Revision() string { return revision(debug.ReadBuildInfo) }

func revision(read func() (*debug.BuildInfo, bool)) string {
	bi, ok := read()
	if !ok || bi == nil {
		return "unknown"
	}
	var rev string
	var dirty bool
	for _, s := range bi.Settings {
		switch s.Key {
		case "vcs.revision":
			rev = s.Value
		case "vcs.modified":
			dirty = s.Value == "true"
		}
	}
	if rev == "" {
		return "unknown"
	}
	if len(rev) > 12 {
		rev = rev[:12]
	}
	if dirty {
		rev += "-dirty"
	}
	return rev
}
