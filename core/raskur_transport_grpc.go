//go:build raskur && raskur_grpc

package core

import (
	"github.com/xtls/xray-core/transport/internet"
	"github.com/xtls/xray-core/transport/internet/grpc"
)

const raskurVariant = "grpc"

func init() {
	Transports["grpc"] = internet.Transport{NewConfig: func() interface{} { return new(grpc.Config) }, NewDialer: grpc.NewDialer, Listen: grpc.Listen}
}
