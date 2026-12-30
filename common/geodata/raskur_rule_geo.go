//go:build raskur

package geodata

import "github.com/xtls/xray-core/common/errors"

func parseGeoIPRule(string, bool) (*IPRule_Geoip, error) {
	return nil, errors.New("geoip rules are not available in raskur-core, use plain IPs and CIDRs")
}

func parseGeoSiteRule(string) (*DomainRule_Geosite, error) {
	return nil, errors.New(`geosite rules are not available in raskur-core, use "domain:", "full:", "keyword:" or "regexp:"`)
}
