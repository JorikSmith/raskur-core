//go:build raskur

package conf

import (
	"github.com/xtls/xray-core/common/errors"
	"google.golang.org/protobuf/proto"
)

func notInBuild(feature string) error {
	return errors.New(feature, " is not available in raskur-core")
}

type (
	HTTPServerConfig        struct{}
	HTTPClientConfig        struct{}
	SocksServerConfig       struct{}
	SocksClientConfig       struct{}
	ShadowsocksServerConfig struct{}
	ShadowsocksClientConfig struct{}
	VMessInboundConfig      struct{}
	VMessOutboundConfig     struct{}
	TrojanServerConfig      struct{}
	TrojanClientConfig      struct{}
	HysteriaServerConfig    struct{}
	HysteriaClientConfig    struct{}
	MasqueServerConfig      struct{}
	MasqueClientConfig      struct{}
	WireGuardConfig         struct{}
	TunConfig               struct{}
	LoopbackConfig          struct{}
	DNSOutboundConfig       struct{}
	DNSConfig               struct{}
	FakeDNSConfig           struct{}
	APIConfig               struct{}
	MetricsConfig           struct{}
	ObservatoryConfig       struct{}
	BurstObservatoryConfig  struct{}
	GeodataConfig           struct{}
	KCPConfig               struct{}
	WebSocketConfig         struct{}
	HttpUpgradeConfig       struct{}
	HysteriaConfig          struct{}
	MasqueConfig            struct{}
)

func (*HTTPServerConfig) Build() (proto.Message, error) { return nil, notInBuild(`http inbound`) }
func (*HTTPClientConfig) Build() (proto.Message, error) { return nil, notInBuild(`http outbound`) }
func (*SocksServerConfig) Build() (proto.Message, error) {
	return nil, notInBuild(`socks/mixed inbound`)
}
func (*SocksClientConfig) Build() (proto.Message, error) { return nil, notInBuild(`socks outbound`) }
func (*ShadowsocksServerConfig) Build() (proto.Message, error) {
	return nil, notInBuild(`shadowsocks inbound`)
}
func (*ShadowsocksClientConfig) Build() (proto.Message, error) {
	return nil, notInBuild(`shadowsocks outbound`)
}
func (*VMessInboundConfig) Build() (proto.Message, error)  { return nil, notInBuild(`vmess inbound`) }
func (*VMessOutboundConfig) Build() (proto.Message, error) { return nil, notInBuild(`vmess outbound`) }
func (*TrojanServerConfig) Build() (proto.Message, error)  { return nil, notInBuild(`trojan inbound`) }
func (*TrojanClientConfig) Build() (proto.Message, error)  { return nil, notInBuild(`trojan outbound`) }
func (*HysteriaServerConfig) Build() (proto.Message, error) {
	return nil, notInBuild(`hysteria inbound`)
}
func (*HysteriaClientConfig) Build() (proto.Message, error) {
	return nil, notInBuild(`hysteria outbound`)
}
func (*MasqueServerConfig) Build() (proto.Message, error) { return nil, notInBuild(`masque inbound`) }
func (*MasqueClientConfig) Build() (proto.Message, error) { return nil, notInBuild(`masque outbound`) }
func (*WireGuardConfig) Build() (proto.Message, error)    { return nil, notInBuild(`wireguard`) }
func (*TunConfig) Build() (proto.Message, error)          { return nil, notInBuild(`tun inbound`) }
func (*LoopbackConfig) Build() (proto.Message, error)     { return nil, notInBuild(`loopback outbound`) }
func (*DNSOutboundConfig) Build() (proto.Message, error)  { return nil, notInBuild(`dns outbound`) }
func (*DNSConfig) Build() (proto.Message, error)          { return nil, notInBuild(`"dns"`) }
func (*FakeDNSConfig) Build() (proto.Message, error)      { return nil, notInBuild(`"fakeDns"`) }
func (*APIConfig) Build() (proto.Message, error)          { return nil, notInBuild(`"api"`) }
func (*MetricsConfig) Build() (proto.Message, error)      { return nil, notInBuild(`"metrics"`) }
func (*ObservatoryConfig) Build() (proto.Message, error)  { return nil, notInBuild(`"observatory"`) }
func (*BurstObservatoryConfig) Build() (proto.Message, error) {
	return nil, notInBuild(`"burstObservatory"`)
}
func (*GeodataConfig) Build() (proto.Message, error)   { return nil, notInBuild(`"geodata"`) }
func (*KCPConfig) Build() (proto.Message, error)       { return nil, notInBuild(`"kcpSettings"`) }
func (*WebSocketConfig) Build() (proto.Message, error) { return nil, notInBuild(`"wsSettings"`) }
func (*HttpUpgradeConfig) Build() (proto.Message, error) {
	return nil, notInBuild(`"httpupgradeSettings"`)
}
func (*HysteriaConfig) Build() (proto.Message, error) { return nil, notInBuild(`"hysteriaSettings"`) }
func (*MasqueConfig) Build() (proto.Message, error)   { return nil, notInBuild(`"masqueSettings"`) }
