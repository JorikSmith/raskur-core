//go:build raskur && raskur_grpc

package raskur

var (
	streams = map[string]string{
		"grpc":       `"network": "grpc", "grpcSettings": {"serviceName": "svc"}`,
		"grpc-multi": `"network": "grpc", "grpcSettings": {"serviceName": "svc", "multiMode": true}`,
	}
	foreign = []string{`"network": "xhttp"`}
)
