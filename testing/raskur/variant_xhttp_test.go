//go:build raskur && raskur_xhttp

package raskur

var (
	streams = map[string]string{
		"xhttp-auto":       `"network": "xhttp", "xhttpSettings": {"path": "/x"}`,
		"xhttp-packet-up":  `"network": "xhttp", "xhttpSettings": {"path": "/x", "mode": "packet-up"}`,
		"xhttp-stream-up":  `"network": "xhttp", "xhttpSettings": {"path": "/x", "mode": "stream-up"}`,
		"xhttp-stream-one": `"network": "xhttp", "xhttpSettings": {"path": "/x", "mode": "stream-one"}`,
	}
	foreign = []string{`"network": "grpc"`}
)
