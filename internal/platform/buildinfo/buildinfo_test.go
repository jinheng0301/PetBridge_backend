package buildinfo

import (
	"runtime/debug"
	"testing"
)

func info(settings ...string) func() (*debug.BuildInfo, bool) {
	return func() (*debug.BuildInfo, bool) {
		bi := &debug.BuildInfo{}
		for i := 0; i+1 < len(settings); i += 2 {
			bi.Settings = append(bi.Settings, debug.BuildSetting{Key: settings[i], Value: settings[i+1]})
		}
		return bi, true
	}
}

func TestRevision(t *testing.T) {
	cases := []struct {
		name string
		read func() (*debug.BuildInfo, bool)
		want string
	}{
		{"none", func() (*debug.BuildInfo, bool) { return nil, false }, "unknown"},
		{"no vcs", info(), "unknown"},
		{"clean", info("vcs.revision", "598caf6a1b2c3d4e5f60718293a4b5c6d7e8f901", "vcs.modified", "false"), "598caf6a1b2c"},
		{"dirty", info("vcs.revision", "598caf6a1b2c3d4e5f60718293a4b5c6d7e8f901", "vcs.modified", "true"), "598caf6a1b2c-dirty"},
		{"short", info("vcs.revision", "abc"), "abc"},
	}
	for _, c := range cases {
		if got := revision(c.read); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}
