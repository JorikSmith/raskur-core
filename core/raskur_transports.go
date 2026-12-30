//go:build raskur

package core

import (
	"github.com/xtls/xray-core/transport/internet"
	"github.com/xtls/xray-core/transport/internet/raw"
)

var Transports = map[string]internet.Transport{
	"raw": {NewConfig: func() interface{} { return new(raw.Config) }, NewDialer: internet.DialerFromFunc(raw.Dial), Listen: raw.ListenTCP},
}

func init() {
	internet.Transports = Transports
}
