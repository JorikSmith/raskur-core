//go:build raskur && !raskur_grpc

package conf

import "google.golang.org/protobuf/proto"

type GRPCConfig struct{}

func (*GRPCConfig) Build() (proto.Message, error) { return nil, notInBuild(`"grpcSettings"`) }
