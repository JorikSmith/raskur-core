//go:build raskur

package tls

import (
	"crypto/x509"
	"sync"
)

var bundleCertPool = sync.OnceValue(x509.NewCertPool)
