//go:build raskur && !raskur_xhttp

package conf

import "google.golang.org/protobuf/proto"

type SplitHTTPConfig struct{}

func (*SplitHTTPConfig) Build() (proto.Message, error) { return nil, notInBuild(`"xhttpSettings"`) }
