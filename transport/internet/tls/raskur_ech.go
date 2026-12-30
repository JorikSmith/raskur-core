//go:build raskur

package tls

import (
	"crypto/tls"

	"github.com/xtls/xray-core/common/errors"
)

func ApplyECH(*Config, *tls.Config) error {
	return errors.New("ECH is not available in raskur-core")
}
