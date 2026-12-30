//go:build raskur

package splithttp

import (
	"context"
	gotls "crypto/tls"
	"net/http"
	"time"

	"github.com/xtls/xray-core/common/errors"
	"github.com/xtls/xray-core/common/net"
	"github.com/xtls/xray-core/transport/internet"
)

var errNoH3 = errors.New("XHTTP over HTTP/3 is not available in raskur-core")

func hasBrowserDialer() bool { return false }

func newBrowserClient(*Config) DialerClient { return nil }

type noH3Transport struct{}

func (noH3Transport) RoundTrip(*http.Request) (*http.Response, error) { return nil, errNoH3 }

func newH3Transport(*internet.MemoryStreamConfig, net.Destination, *gotls.Config, time.Duration) http.RoundTripper {
	return noH3Transport{}
}

func closeH3Transport(http.RoundTripper) {}

type h3Listener struct{}

func (*h3Listener) listen(context.Context, net.Address, net.Port, *internet.MemoryStreamConfig, *gotls.Config, http.Handler) error {
	return errNoH3
}

func (*h3Listener) Addr() net.Addr { return nil }

func (*h3Listener) Close() error { return nil }
