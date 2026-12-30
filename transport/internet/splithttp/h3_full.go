//go:build !raskur

package splithttp

import (
	"context"
	"crypto/rand"
	gotls "crypto/tls"
	"net/http"
	"runtime"
	"time"

	"github.com/apernet/quic-go"
	"github.com/apernet/quic-go/http3"

	"github.com/xtls/xray-core/common"
	"github.com/xtls/xray-core/common/errors"
	"github.com/xtls/xray-core/common/net"
	internet "github.com/xtls/xray-core/transport/internet"
	"github.com/xtls/xray-core/transport/internet/browser_dialer"
	"github.com/xtls/xray-core/transport/internet/hysteria/congestion"
	"github.com/xtls/xray-core/transport/internet/hysteria/congestion/bbr"
)

func hasBrowserDialer() bool { return browser_dialer.HasBrowserDialer() }

func newBrowserClient(config *Config) DialerClient {
	return &BrowserDialerClient{transportConfig: config}
}

func newH3Transport(streamSettings *internet.MemoryStreamConfig, dest net.Destination, gotlsConfig *gotls.Config, keepAlivePeriod time.Duration) http.RoundTripper {
	quicParams := streamSettings.QuicParams
	if quicParams == nil {
		quicParams = &internet.QuicParams{
			BbrProfile: string(bbr.ProfileStandard),
		}
	}

	quicConfig := &quic.Config{
		InitialStreamReceiveWindow:     quicParams.InitStreamReceiveWindow,
		MaxStreamReceiveWindow:         quicParams.MaxStreamReceiveWindow,
		InitialConnectionReceiveWindow: quicParams.InitConnReceiveWindow,
		MaxConnectionReceiveWindow:     quicParams.MaxConnReceiveWindow,
		MaxIdleTimeout:                 time.Duration(quicParams.MaxIdleTimeout) * time.Second,
		KeepAlivePeriod:                time.Duration(quicParams.KeepAlivePeriod) * time.Second,
		MaxIncomingStreams:             quicParams.MaxIncomingStreams,
		DisablePathMTUDiscovery:        quicParams.DisablePathMtuDiscovery || (runtime.GOOS != "linux" && runtime.GOOS != "windows" && runtime.GOOS != "darwin"),
		ChromeParrot:                   !quicParams.DisableChromeParrot,
	}
	if quicParams.MaxIdleTimeout == 0 {
		quicConfig.MaxIdleTimeout = net.ConnIdleTimeout
	}
	if quicParams.KeepAlivePeriod == 0 {
		if keepAlivePeriod == 0 {
			quicConfig.KeepAlivePeriod = net.QuicgoH3KeepAlivePeriod
		} else if keepAlivePeriod > 0 {
			quicConfig.KeepAlivePeriod = keepAlivePeriod
		}
	}
	if quicParams.MaxIncomingStreams == 0 {
		// these two are defaults of quic-go/http3. the default of quic-go (no
		// http3) is different, so it is hardcoded here for clarity.
		// https://github.com/quic-go/quic-go/blob/b8ea5c798155950fb5bbfdd06cad1939c9355878/http3/client.go#L36-L39
		quicConfig.MaxIncomingStreams = -1
	}

	return &http3.Transport{
		QUICConfig:      quicConfig,
		TLSClientConfig: gotlsConfig,
		Dial: func(ctx context.Context, addr string, tlsCfg *gotls.Config, cfg *quic.Config) (*quic.Conn, error) {
			rawConn, err := streamSettings.FinalMask.DialUDP(ctx, dest)
			if err != nil {
				return nil, errors.New("failed to dial to dest").Base(err)
			}
			pktConn, udpAddr := internet.PacketConnFromConn(rawConn)

			tr := &quic.Transport{Conn: pktConn, DisableGSO: quicParams.DisableGSO}

			if !quicParams.DisableChromeParrot {
				tr.ConnectionIDGenerator = quic.ZeroLengthConnectionIDGenerator{}
				tlsCfg.GetCertificate = nil
			}

			conn, err := tr.DialEarly(ctx, udpAddr, tlsCfg, cfg)
			if err != nil {
				// pktConn first: tr.Close() waits for the read from it to return, which with dialerProxy has no deadline
				pktConn.Close()
				tr.Close()
				return nil, err
			}
			context.AfterFunc(conn.Context(), func() { pktConn.Close(); tr.Close() })

			switch quicParams.Congestion {
			case "reno":
			case "", "bbr":
				congestion.UseBBR(conn, bbr.Profile(quicParams.BbrProfile))
			case "force-brutal":
				congestion.UseBrutal(conn, quicParams.BrutalUp, quicParams.BrutalDisableLossCompensation)
			default:
				panic(quicParams.Congestion)
			}

			return conn, nil
		},
	}
}

func closeH3Transport(transport http.RoundTripper) {
	if h3Transport, ok := transport.(*http3.Transport); ok {
		h3Transport.Close()
	}
}

type h3Listener struct {
	server   *http3.Server
	listener http3.QUICListener
}

func (l *h3Listener) listen(ctx context.Context, address net.Address, port net.Port, streamSettings *internet.MemoryStreamConfig, tlsConfig *gotls.Config, handler http.Handler) error {
	pktConn, err := streamSettings.FinalMask.ListenUDP(ctx, &net.UDPAddr{IP: address.IP(), Port: int(port)})
	if err != nil {
		return errors.New("failed to listen UDP for XHTTP/3 on ", address, ":", port).Base(err)
	}

	quicParams := streamSettings.QuicParams
	if quicParams == nil {
		quicParams = &internet.QuicParams{
			BbrProfile: string(bbr.ProfileStandard),
		}
	}

	quicConfig := &quic.Config{
		InitialStreamReceiveWindow:     quicParams.InitStreamReceiveWindow,
		MaxStreamReceiveWindow:         quicParams.MaxStreamReceiveWindow,
		InitialConnectionReceiveWindow: quicParams.InitConnReceiveWindow,
		MaxConnectionReceiveWindow:     quicParams.MaxConnReceiveWindow,
		MaxIdleTimeout:                 time.Duration(quicParams.MaxIdleTimeout) * time.Second,
		MaxIncomingStreams:             quicParams.MaxIncomingStreams,
		DisablePathMTUDiscovery:        quicParams.DisablePathMtuDiscovery || (runtime.GOOS != "linux" && runtime.GOOS != "windows" && runtime.GOOS != "darwin"),
	}

	var k *quic.StatelessResetKey
	if !quicParams.DisableStatelessReset {
		k = &quic.StatelessResetKey{}
		common.Must2(rand.Read((*k)[:]))
	}

	tr := &quic.Transport{Conn: pktConn, DisableGSO: quicParams.DisableGSO, StatelessResetKey: k}

	l.listener, err = tr.ListenEarly(tlsConfig, quicConfig)
	if err != nil {
		_ = tr.Close()
		_ = pktConn.Close()
		return errors.New("failed to listen QUIC for XHTTP/3 on ", address, ":", port).Base(err)
	}
	l.listener = &QListener{
		QUICListener: l.listener,
		quicParams:   quicParams,
	}
	errors.LogInfo(ctx, "listening QUIC for XHTTP/3 on ", address, ":", port)

	l.server = &http3.Server{
		Handler: handler,
	}
	go func() {
		if err := l.server.ServeListener(l.listener); err != nil {
			errors.LogErrorInner(ctx, err, "failed to serve HTTP/3 for XHTTP/3")
		}
		_ = tr.Close()
		_ = pktConn.Close()
	}()
	return nil
}

func (l *h3Listener) Addr() net.Addr { return l.listener.Addr() }

func (l *h3Listener) Close() error { return l.server.Close() }

type QListener struct {
	http3.QUICListener
	quicParams *internet.QuicParams
}

func (l *QListener) Accept(ctx context.Context) (*quic.Conn, error) {
	conn, err := l.QUICListener.Accept(ctx)
	if err != nil {
		return nil, err
	}
	switch l.quicParams.Congestion {
	case "reno":
	case "", "bbr":
		congestion.UseBBR(conn, bbr.Profile(l.quicParams.BbrProfile))
	case "force-brutal":
		congestion.UseBrutal(conn, l.quicParams.BrutalUp, l.quicParams.BrutalDisableLossCompensation)
	default:
		panic(l.quicParams.Congestion)
	}
	return conn, nil
}
