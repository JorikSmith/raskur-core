//go:build raskur

package conf

import (
	"github.com/xtls/xray-core/common/errors"
	"github.com/xtls/xray-core/common/serial"
	"github.com/xtls/xray-core/transport/internet"
	"github.com/xtls/xray-core/transport/internet/finalmask/proxyprotocol"
)

type (
	TLSConfig    struct{}
	XDriveConfig struct{}
	FinalMask    struct{}
)

func checkTransport(name string) error {
	if _, ok := internet.Transports[name]; ok {
		return nil
	}
	err := notInBuild(`"network": "` + name + `"`)
	if name == "grpc" || name == "xhttp" {
		return errors.New("use the raskur-core-", name, " build").Base(err)
	}
	return err
}

func (c *StreamConfig) buildTLS(*internet.StreamConfig) (bool, error) {
	return false, notInBuild(`"security": "tls"`)
}

func (c *StreamConfig) buildXDrive(*internet.StreamConfig, bool) error {
	if c.XDRIVESettings != nil {
		return notInBuild(`"xdriveSettings"`)
	}
	return nil
}

func (c *StreamConfig) buildFinalMask(*internet.StreamConfig, bool) error {
	if c.FinalMask != nil {
		return notInBuild(`"finalmask"`)
	}
	return nil
}

func addProxyProtocolMask(config *internet.StreamConfig, version uint32) {
	mask := serial.ToTypedMessage(&proxyprotocol.Config{Version: version})
	for _, existing := range config.Tcpmasks {
		if existing.Type == mask.Type {
			return
		}
	}
	// Put the header directly on the socket, before the other masks.
	config.Tcpmasks = append(config.Tcpmasks, mask)
}
