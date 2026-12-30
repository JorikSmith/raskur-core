//go:build raskur

package conf

import (
	"encoding/json"

	"github.com/xtls/xray-core/common/errors"
)

func (c *VLessOutboundConfig) loadLegacyVnext() error {
	var servers []struct {
		Address Address           `json:"address"`
		Port    uint16            `json:"port"`
		Users   []json.RawMessage `json:"users"`
	}
	if err := json.Unmarshal(c.LegacyVnext, &servers); err != nil {
		return errors.New(`VLESS outbound: invalid "vnext"`).Base(err)
	}
	if len(servers) != 1 || len(servers[0].Users) != 1 {
		return errors.New(`VLESS outbound: "vnext" must have exactly one server with one user`)
	}
	if err := json.Unmarshal(servers[0].Users[0], c); err != nil {
		return errors.New(`VLESS outbound: invalid user in "vnext"`).Base(err)
	}
	c.Address, c.Port = servers[0].Address, servers[0].Port
	return nil
}
