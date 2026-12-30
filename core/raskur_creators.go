//go:build raskur

package core

import (
	"context"

	"github.com/xtls/xray-core/common/errors"
	"github.com/xtls/xray-core/common/serial"
	"github.com/xtls/xray-core/proxy"
	"github.com/xtls/xray-core/proxy/dokodemo"
	"github.com/xtls/xray-core/proxy/freedom"
	vlessinbound "github.com/xtls/xray-core/proxy/vless/inbound"
	vlessoutbound "github.com/xtls/xray-core/proxy/vless/outbound"
	"google.golang.org/protobuf/proto"
)

type Creator[F any] struct {
	NewConfig func() proto.Message
	Build     F
}

type (
	ProxyInboundCreator  = Creator[func(context.Context, proto.Message) (proxy.Inbound, error)]
	ProxyOutboundCreator = Creator[func(context.Context, proto.Message) (proxy.Outbound, error)]
)

var ProxyInbounds = map[string]ProxyInboundCreator{
	serial.GetMessageType((*dokodemo.Config)(nil)):     inboundCreator(dokodemo.New),
	serial.GetMessageType((*vlessinbound.Config)(nil)): inboundCreator(vlessinbound.New),
}

var ProxyOutbounds = map[string]ProxyOutboundCreator{
	serial.GetMessageType((*freedom.Config)(nil)):       outboundCreator(freedom.New),
	serial.GetMessageType((*vlessoutbound.Config)(nil)): outboundCreator(vlessoutbound.New),
}

func inboundCreator[T proxy.Inbound, C any, P interface {
	*C
	proto.Message
}](build func(context.Context, P) (T, error)) ProxyInboundCreator {
	return ProxyInboundCreator{
		NewConfig: func() proto.Message { return P(new(C)) },
		Build: func(ctx context.Context, config proto.Message) (proxy.Inbound, error) {
			return build(ctx, config.(P))
		},
	}
}

func outboundCreator[T proxy.Outbound, C any, P interface {
	*C
	proto.Message
}](build func(context.Context, P) (T, error)) ProxyOutboundCreator {
	return ProxyOutboundCreator{
		NewConfig: func() proto.Message { return P(new(C)) },
		Build: func(ctx context.Context, config proto.Message) (proxy.Outbound, error) {
			return build(ctx, config.(P))
		},
	}
}

func decodeConfig[F any](message *serial.TypedMessage, creators map[string]Creator[F], kind string) (F, proto.Message, error) {
	var zero F
	if message == nil {
		return zero, nil, errors.New("missing ", kind, " configuration")
	}
	creator, ok := creators[message.Type]
	if !ok {
		return zero, nil, errors.New("unsupported ", kind, " configuration: ", message.Type)
	}
	config := creator.NewConfig()
	if err := proto.Unmarshal(message.Value, config); err != nil {
		return zero, nil, errors.New("failed to decode ", kind, " configuration: ", message.Type).Base(err)
	}
	return creator.Build, config, nil
}

func NewInboundProxy(ctx context.Context, message *serial.TypedMessage) (proxy.Inbound, proto.Message, error) {
	build, config, err := decodeConfig(message, ProxyInbounds, "inbound proxy")
	if err != nil {
		return nil, nil, err
	}
	p, err := build(ctx, config)
	return p, config, err
}

func NewOutboundProxy(ctx context.Context, message *serial.TypedMessage) (proxy.Outbound, proto.Message, error) {
	build, config, err := decodeConfig(message, ProxyOutbounds, "outbound proxy")
	if err != nil {
		return nil, nil, err
	}
	p, err := build(ctx, config)
	return p, config, err
}
