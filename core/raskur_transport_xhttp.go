//go:build raskur && raskur_xhttp

package core

import (
	"github.com/xtls/xray-core/transport/internet"
	"github.com/xtls/xray-core/transport/internet/splithttp"
)

const raskurVariant = "xhttp"

func init() {
	Transports["xhttp"] = internet.Transport{NewConfig: func() interface{} { return new(splithttp.Config) }, NewDialer: splithttp.NewDialer, Listen: splithttp.ListenXH}
}
