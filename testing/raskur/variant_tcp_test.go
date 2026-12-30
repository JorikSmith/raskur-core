//go:build raskur && !raskur_grpc && !raskur_xhttp

package raskur

var (
	streams = map[string]string{}
	foreign = []string{`"network": "grpc"`, `"network": "xhttp"`}
)
