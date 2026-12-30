//go:build !raskur

package conf

import (
	"context"
	"slices"
	"strings"

	utls "github.com/refraction-networking/utls"

	"github.com/xtls/xray-core/common/errors"
	"github.com/xtls/xray-core/common/serial"
	"github.com/xtls/xray-core/transport/internet"
	"github.com/xtls/xray-core/transport/internet/tls"
)

func checkTransport(string) error { return nil }

func (c *StreamConfig) buildTLS(config *internet.StreamConfig) (xdriveH3 bool, err error) {
	tlsSettings := c.TLSSettings
	if tlsSettings == nil {
		tlsSettings = &TLSConfig{}
	}
	ts, err := tlsSettings.Build()
	if err != nil {
		return false, errors.New("Failed to build TLS config.").Base(err)
	}
	tm := serial.ToTypedMessage(ts)
	config.SecuritySettings = append(config.SecuritySettings, tm)
	config.SecurityType = tm.Type
	xdriveH3 = config.ProtocolName == "xdrive" && tlsSettings.ALPN != nil && slices.Equal(*tlsSettings.ALPN, StringList{"h3"})
	if config.ProtocolName == "xdrive" && tlsSettings.ALPN != nil && slices.Equal(*tlsSettings.ALPN, StringList{"http/1.1"}) && tlsSettings.ECHConfigList == "" {
		// a fingerprint puts its own ALPN into the hello, except Go TLS and the
		// randomized ones, which take it from the config or send none
		if fp := tls.GetFingerprint(strings.ToLower(tlsSettings.Fingerprint)); fp != nil && fp.Client != utls.HelloGolang.Client &&
			!strings.HasPrefix(fp.Client, utls.HelloRandomized.Client) {
			errors.LogWarning(context.Background(), `XDRIVE: "alpn" ["http/1.1"] reaches the wire only inside ECH, without "echConfigList" the hello carries the ALPN of the fingerprint and the server may pick h2`)
		}
	}
	return xdriveH3, nil
}

func (c *StreamConfig) buildXDrive(config *internet.StreamConfig, xdriveH3 bool) error {
	if c.XDRIVESettings != nil {
		c.XDRIVESettings.h3 = xdriveH3
		xs, err := c.XDRIVESettings.Build()
		if err != nil {
			return errors.New("Failed to build XDRIVE config.").Base(err)
		}
		config.TransportSettings = append(config.TransportSettings, &internet.TransportConfig{
			ProtocolName: "xdrive",
			Settings:     serial.ToTypedMessage(xs),
		})
	}
	return nil
}

func (c *StreamConfig) buildFinalMask(config *internet.StreamConfig, xdriveH3 bool) error {
	if c.FinalMask != nil {
		for _, mask := range c.FinalMask.Tcp {
			proto, err := mask.Build(true)
			if err != nil {
				return errors.New("failed to build mask with type ", mask.Type).Base(err)
			}
			config.Tcpmasks = append(config.Tcpmasks, serial.ToTypedMessage(proto))
		}
		for _, mask := range c.FinalMask.Udp {
			proto, err := mask.Build(false)
			if err != nil {
				return errors.New("failed to build mask with type ", mask.Type).Base(err)
			}
			config.Udpmasks = append(config.Udpmasks, serial.ToTypedMessage(proto))
		}
		if c.FinalMask.QuicParams != nil {
			proto, err := c.FinalMask.QuicParams.Build()
			if err != nil {
				return err
			}
			config.QuicParams = proto.(*internet.QuicParams)
		}
	}

	if xdriveH3 && c.FinalMask != nil {
		if c.XDRIVESettings != nil && c.XDRIVESettings.Service == "google-drive" {
			// noise only sends datagrams of its own ahead of the QUIC ones, the
			// other masks change those or need a peer that undoes them
			for _, mask := range c.FinalMask.Udp {
				if strings.ToLower(mask.Type) != "noise" {
					return errors.New(`XDRIVE: over h3 to Google Drive the only "udp" mask that works is "noise", not "`, mask.Type, `"`)
				}
			}
		}
		if config.QuicParams != nil && (config.QuicParams.Congestion == "brutal" || config.QuicParams.Congestion == "force-brutal") {
			return errors.New(`XDRIVE: brutal is for Hysteria servers, over h3 "congestion" is "bbr" or "reno", not "`, config.QuicParams.Congestion, `"`)
		}
	}
	return nil
}
