//go:build !raskur

package conf

import (
	"github.com/xtls/xray-core/common/errors"
	"github.com/xtls/xray-core/common/net"
	"github.com/xtls/xray-core/proxy/masque"
	"github.com/xtls/xray-core/proxy/vless"
	"github.com/xtls/xray-core/proxy/vless/inbound"
	"github.com/xtls/xray-core/proxy/vless/outbound"
	"github.com/xtls/xray-core/transport/internet"
	"google.golang.org/protobuf/proto"
)

var (
	inboundConfigLoader = NewJSONConfigLoader(ConfigCreatorCache{
		"tunnel":        func() interface{} { return new(DokodemoConfig) },
		"dokodemo-door": func() interface{} { return new(DokodemoConfig) },
		"http":          func() interface{} { return new(HTTPServerConfig) },
		"shadowsocks":   func() interface{} { return new(ShadowsocksServerConfig) },
		"mixed":         func() interface{} { return new(SocksServerConfig) },
		"socks":         func() interface{} { return new(SocksServerConfig) },
		"vless":         func() interface{} { return new(VLessInboundConfig) },
		"vmess":         func() interface{} { return new(VMessInboundConfig) },
		"trojan":        func() interface{} { return new(TrojanServerConfig) },
		"wireguard":     func() interface{} { return &WireGuardConfig{IsClient: false} },
		"hysteria":      func() interface{} { return new(HysteriaServerConfig) },
		"masque":        func() interface{} { return new(MasqueServerConfig) },
		"tun":           func() interface{} { return new(TunConfig) },
	}, "protocol", "settings")

	outboundConfigLoader = NewJSONConfigLoader(ConfigCreatorCache{
		"block":       func() interface{} { return new(BlackholeConfig) },
		"blackhole":   func() interface{} { return new(BlackholeConfig) },
		"loopback":    func() interface{} { return new(LoopbackConfig) },
		"direct":      func() interface{} { return new(FreedomConfig) },
		"freedom":     func() interface{} { return new(FreedomConfig) },
		"http":        func() interface{} { return new(HTTPClientConfig) },
		"shadowsocks": func() interface{} { return new(ShadowsocksClientConfig) },
		"socks":       func() interface{} { return new(SocksClientConfig) },
		"vless":       func() interface{} { return new(VLessOutboundConfig) },
		"vmess":       func() interface{} { return new(VMessOutboundConfig) },
		"trojan":      func() interface{} { return new(TrojanClientConfig) },
		"hysteria":    func() interface{} { return new(HysteriaClientConfig) },
		"masque":      func() interface{} { return new(MasqueClientConfig) },
		"dns":         func() interface{} { return new(DNSOutboundConfig) },
		"wireguard":   func() interface{} { return &WireGuardConfig{IsClient: true} },
	}, "protocol", "settings")
)

// validateXDrive allows only encrypted VLESS on xdrive, with native multiplex on every client connection.
func validateXDrive(ts proto.Message, ss *internet.StreamConfig, pl *net.PortList) error {
	if ss == nil || ss.ProtocolName != "xdrive" {
		return nil
	}
	switch c := ts.(type) {
	case *outbound.Config:
		a, err := c.Vnext.User.Account.GetInstance()
		if err != nil {
			return err
		}
		account := a.(*vless.Account)
		if account.Flow != "" {
			return errors.New(`the xdrive transport doesn't support VLESS "flow"`)
		}
		if account.Encryption == "none" {
			return errors.New(`the xdrive transport needs VLESS "encryption", run "xray vlessenc" to get one`)
		}
		// Reverse opens its own multiplexed connection.
		if account.Reverse == nil {
			if c.Multiplex == nil {
				c.Multiplex = &vless.Multiplex{MaxInnerConns: 128}
			}
			if c.Multiplex.XudpProxyUDP443 == "skip" {
				return errors.New(`the xdrive transport does not support "xudpProxyUDP443":"skip"`)
			}
		}
		if account.Testpre != 0 {
			return errors.New(`the xdrive transport doesn't support VLESS "testpre"`)
		}
	case *inbound.Config:
		if c.Decryption == "none" {
			return errors.New(`the xdrive transport needs VLESS "decryption", run "xray vlessenc" to get one`)
		}
		for _, user := range c.Users {
			a, err := user.Account.GetInstance()
			if err != nil {
				return err
			}
			if a.(*vless.Account).Flow != "" {
				return errors.New(`the xdrive transport doesn't support VLESS "flow"`)
			}
		}
		// every port gets its own listener on the same folder, and each of them accepts the same session
		if pl != nil && len(pl.Ports()) != 1 {
			return errors.New("the xdrive transport can only listen on one port")
		}
	default:
		return errors.New("the xdrive transport can only be used by VLESS")
	}
	return nil
}

func validateMasqueInbound(ts proto.Message, ss *internet.StreamConfig) error {
	if _, ok := ts.(*masque.ServerConfig); !ok && ss != nil && ss.ProtocolName == "masque" {
		return errors.New("the masque transport can only be used by the masque inbound")
	}
	return nil
}

func validateMasqueOutbound(ts proto.Message, ss *internet.StreamConfig) error {
	if _, ok := ts.(*masque.ClientConfig); !ok && ss != nil && ss.ProtocolName == "masque" {
		return errors.New("the masque transport can only be used by the masque outbound")
	}
	return nil
}

func validateTrojanSecurity(rawConfig interface{}) error {
	if tjCfg, ok := rawConfig.(*TrojanClientConfig); ok {
		if requiresTransportSecurity(&tjCfg.Address) {
			return errors.New("trojan without TLS is prohibited unless the server address is a private IP or domain")
		}
	}
	return nil
}
