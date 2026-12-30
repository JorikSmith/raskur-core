//go:build raskur

package core

import (
	"runtime"

	"github.com/xtls/xray-core/common/serial"
)

var raskurRelease = "dev"

func VersionStatement() []string {
	return []string{
		serial.Concat("raskur-core ", Version(), "-", raskurRelease, " ", raskurVariant),
		serial.Concat("based on Xray-core v", Version(), " (", build, ", ", runtime.Version(), " ", runtime.GOOS, "/", runtime.GOARCH, ")"),
	}
}
