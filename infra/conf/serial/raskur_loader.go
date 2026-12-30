//go:build raskur

package serial

import (
	"io"

	"github.com/xtls/xray-core/common/errors"
	"github.com/xtls/xray-core/core/configpb"
	"github.com/xtls/xray-core/infra/conf"
)

func DecodeTOMLConfig(io.Reader) (*conf.Config, error) {
	return nil, errors.New("TOML configs are not available in raskur-core, use JSON")
}

func DecodeYAMLConfig(io.Reader) (*conf.Config, error) {
	return nil, errors.New("YAML configs are not available in raskur-core, use JSON")
}

func LoadTOMLConfig(r io.Reader) (*configpb.Config, error) {
	_, err := DecodeTOMLConfig(r)
	return nil, err
}

func LoadYAMLConfig(r io.Reader) (*configpb.Config, error) {
	_, err := DecodeYAMLConfig(r)
	return nil, err
}

func MergeConfigFromFiles([]*configpb.ConfigSource) (string, error) {
	return "", errors.New("-dump is not available in raskur-core")
}
