package sdk

import (
	"runtime/debug"
	"sync"
)

const modulePath = "github.com/smartystreets/smartystreets-go-sdk/v2"

// Version reports the SDK version compiled into the calling program. It prefers
// the module version the Go toolchain recorded in the binary, so the value can
// never disagree with the tag that was built. It falls back to VERSION when the
// build carries no module information, when the SDK is the main module, or when
// a replace directive points at a directory.
func Version() string {
	return version()
}

var version = sync.OnceValue(func() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return VERSION
	}
	return versionFrom(info)
})

func versionFrom(info *debug.BuildInfo) string {
	if info == nil {
		return VERSION
	}
	if info.Main.Path == modulePath {
		return usable(info.Main.Version)
	}
	for _, dep := range info.Deps {
		if dep.Path != modulePath {
			continue
		}
		if dep.Replace != nil {
			return usable(dep.Replace.Version)
		}
		return usable(dep.Version)
	}
	return VERSION
}

// usable returns value unless the toolchain recorded no real version for it.
func usable(value string) string {
	if value == "" || value == "(devel)" {
		return VERSION
	}
	return value
}
