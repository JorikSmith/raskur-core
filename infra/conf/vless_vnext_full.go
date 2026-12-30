//go:build !raskur

package conf

import "github.com/xtls/xray-core/common/errors"

func (c *VLessOutboundConfig) loadLegacyVnext() error {
	return errors.PrintRemovedFeatureError(`VLESS outbound "settings.vnext"`, `flat "settings" ("address", "port", ... directly in "settings")`)
}
