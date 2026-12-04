package sdk

import (
	"runtime/debug"
	"strings"
	"testing"

	"github.com/smarty/assertions"
	"github.com/smarty/assertions/should"
)

func TestVersionIsNeverEmpty(t *testing.T) {
	t.Parallel()

	assertions.New(t).So(Version(), should.NotBeBlank)
	assertions.New(t).So(strings.HasPrefix(Version(), "v"), should.BeTrue)
}

func TestVersionFromBuildInfo(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		info *debug.BuildInfo
		want string
	}{
		{
			name: "no build info falls back to the constant",
			info: nil,
			want: VERSION,
		},
		{
			name: "the SDK as a dependency reports the module version",
			info: &debug.BuildInfo{Deps: []*debug.Module{{Path: modulePath, Version: "v2.9.0"}}},
			want: "v2.9.0",
		},
		{
			name: "a pseudo-version is reported as is",
			info: &debug.BuildInfo{Deps: []*debug.Module{{Path: modulePath, Version: "v2.3.1-0.20261204120000-abcdef123456"}}},
			want: "v2.3.1-0.20261204120000-abcdef123456",
		},
		{
			name: "a replace directive naming a module version reports that version",
			info: &debug.BuildInfo{Deps: []*debug.Module{{Path: modulePath, Version: "v2.3.0", Replace: &debug.Module{Path: "example.com/fork/v2", Version: "v2.3.0-fork.1"}}}},
			want: "v2.3.0-fork.1",
		},
		{
			name: "a replace directive naming a directory falls back to the constant",
			info: &debug.BuildInfo{Deps: []*debug.Module{{Path: modulePath, Version: "v2.3.0", Replace: &debug.Module{Path: "../smartystreets-go-sdk", Version: "(devel)"}}}},
			want: VERSION,
		},
		{
			name: "other dependencies are ignored",
			info: &debug.BuildInfo{Deps: []*debug.Module{{Path: "example.com/other", Version: "v9.9.9"}}},
			want: VERSION,
		},
		{
			name: "the SDK as the main module with a VCS version reports it",
			info: &debug.BuildInfo{Main: debug.Module{Path: modulePath, Version: "v2.4.0"}},
			want: "v2.4.0",
		},
		{
			name: "the SDK as the main module in development falls back to the constant",
			info: &debug.BuildInfo{Main: debug.Module{Path: modulePath, Version: "(devel)"}},
			want: VERSION,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			assertions.New(t).So(versionFrom(c.info), should.Equal, c.want)
		})
	}
}
