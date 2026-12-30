//go:build raskur

package raskur

import (
	"bytes"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/xtls/xray-core/core"
)

const (
	userID = "b831381d-6324-4d53-ad4f-8cda48b30811"
	sni    = "localhost"
)

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func freePort() int {
	l := must(net.Listen("tcp", "127.0.0.1:0"))
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

func start(t *testing.T, config string) {
	t.Helper()
	c, err := core.LoadConfig("json", strings.NewReader(config))
	if err != nil {
		t.Fatal(err)
	}
	s, err := core.New(c)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
}

func tlsTarget(t *testing.T) int {
	key := must(ecdsa.GenerateKey(elliptic.P256(), rand.Reader))
	tpl := &x509.Certificate{SerialNumber: big.NewInt(1), DNSNames: []string{sni}, NotAfter: time.Now().Add(time.Hour)}
	der := must(x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key))
	l := must(tls.Listen("tcp", "127.0.0.1:0", &tls.Config{
		Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}},
		NextProtos:   []string{"h2", "http/1.1"},
		MinVersion:   tls.VersionTLS13,
	}))
	t.Cleanup(func() { l.Close() })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func() { io.Copy(io.Discard, c); c.Close() }()
		}
	}()
	return l.Addr().(*net.TCPAddr).Port
}

func echo(t *testing.T) int {
	l := must(net.Listen("tcp", "127.0.0.1:0"))
	port := l.Addr().(*net.TCPAddr).Port
	u := must(net.ListenPacket("udp", fmt.Sprintf("127.0.0.1:%d", port)))
	t.Cleanup(func() { l.Close(); u.Close() })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func() { io.Copy(c, c); c.Close() }()
		}
	}()
	go func() {
		b := make([]byte, 2048)
		for {
			n, a, err := u.ReadFrom(b)
			if err != nil {
				return
			}
			u.WriteTo(b[:n], a)
		}
	}()
	return port
}

func tunnel(t *testing.T, stream, flow string, vnext bool) {
	key := must(ecdh.X25519().GenerateKey(rand.Reader))
	b64 := base64.RawURLEncoding.EncodeToString
	server, client, target, dest := freePort(), freePort(), tlsTarget(t), echo(t)

	start(t, fmt.Sprintf(`{
		"log": {"loglevel": "warning"},
		"inbounds": [{"listen": "127.0.0.1", "port": %d, "protocol": "vless",
			"settings": {"decryption": "none", "clients": [{"id": %q, "flow": %q}]},
			"streamSettings": {%s, "security": "reality", "realitySettings": {
				"target": "127.0.0.1:%d", "serverNames": [%q], "privateKey": %q, "shortIds": ["ab"]}}}],
		"outbounds": [{"protocol": "freedom", "settings": {"firewall": [{"action": "allow", "ip": ["127.0.0.0/8"]}]}}]
	}`, server, userID, flow, stream, target, sni, b64(key.Bytes())))

	settings := fmt.Sprintf(`{"address": "127.0.0.1", "port": %d, "id": %q, "flow": %q, "encryption": "none"}`, server, userID, flow)
	if vnext {
		settings = fmt.Sprintf(`{"vnext": [{"address": "127.0.0.1", "port": %d, "users": [{"id": %q, "flow": %q, "encryption": "none"}]}]}`, server, userID, flow)
	}
	start(t, fmt.Sprintf(`{
		"log": {"loglevel": "warning"},
		"inbounds": [{"listen": "127.0.0.1", "port": %d, "protocol": "dokodemo-door",
			"settings": {"address": "127.0.0.1", "port": %d, "network": "tcp,udp"}}],
		"outbounds": [
			{"tag": "block", "protocol": "blackhole"},
			{"tag": "proxy", "protocol": "vless", "settings": %s,
				"streamSettings": {%s, "security": "reality", "realitySettings": {
					"serverName": %q, "fingerprint": "chrome", "publicKey": %q, "shortId": "ab"}}}],
		"routing": {"rules": [{"type": "field", "ip": ["127.0.0.0/8"], "outboundTag": "proxy"}]}
	}`, client, dest, settings, stream, sni, b64(key.PublicKey().Bytes())))

	addr := fmt.Sprintf("127.0.0.1:%d", client)
	sent := make([]byte, 3<<20)
	rand.Read(sent)
	c := must(net.Dial("tcp", addr))
	defer c.Close()
	c.SetDeadline(time.Now().Add(60 * time.Second))
	go c.Write(sent)
	got := make([]byte, len(sent))
	if _, err := io.ReadFull(c, got); err != nil {
		t.Fatal("tcp: ", err)
	}
	if !bytes.Equal(sent, got) {
		t.Fatal("tcp: data mismatch")
	}

	u := must(net.Dial("udp", addr))
	defer u.Close()
	u.SetDeadline(time.Now().Add(20 * time.Second))
	u.Write(sent[:1200])
	n, err := u.Read(got)
	if err != nil {
		t.Fatal("udp: ", err)
	}
	if !bytes.Equal(sent[:1200], got[:n]) {
		t.Fatal("udp: data mismatch")
	}
}

func TestTraffic(t *testing.T) {
	t.Run("tcp", func(t *testing.T) { tunnel(t, `"network": "tcp"`, "", false) })
	t.Run("tcp-vision", func(t *testing.T) { tunnel(t, `"network": "raw"`, "xtls-rprx-vision", false) })
	t.Run("tcp-vnext", func(t *testing.T) { tunnel(t, `"network": "tcp"`, "xtls-rprx-vision", true) })
	for name, stream := range streams {
		t.Run(name, func(t *testing.T) { tunnel(t, stream, "", false) })
	}
}

func TestRouterConfig(t *testing.T) {
	var config map[string]any
	if err := json.Unmarshal(must(os.ReadFile("testdata/router.json")), &config); err != nil {
		t.Fatal(err)
	}
	check := func(stream string) {
		var extra map[string]any
		if err := json.Unmarshal([]byte("{"+stream+"}"), &extra); err != nil {
			t.Fatal(err)
		}
		ss := config["outbounds"].([]any)[0].(map[string]any)["streamSettings"].(map[string]any)
		for k, v := range extra {
			ss[k] = v
		}
		c, err := core.LoadConfig("json", bytes.NewReader(must(json.Marshal(config))))
		if err != nil {
			t.Fatal(err)
		}
		s, err := core.New(c)
		if err != nil {
			t.Fatal(err)
		}
		s.Close()
	}
	check(`"network": "tcp"`)
	for _, stream := range streams {
		check(stream)
	}
}

func TestRejected(t *testing.T) {
	configs := []string{}
	for _, p := range []string{"http", "socks", "mixed", "vmess", "trojan", "shadowsocks", "wireguard", "hysteria", "masque", "tun"} {
		configs = append(configs, fmt.Sprintf(`{"inbounds": [{"port": 1, "protocol": %q, "settings": {}}]}`, p))
	}
	for _, p := range []string{"http", "socks", "vmess", "trojan", "shadowsocks", "wireguard", "hysteria", "masque", "dns", "loopback"} {
		configs = append(configs, fmt.Sprintf(`{"outbounds": [{"protocol": %q, "settings": {}}]}`, p))
	}
	for _, s := range append(foreign,
		`"network": "ws"`, `"network": "kcp"`, `"network": "httpupgrade"`, `"network": "hysteria"`, `"network": "masque"`, `"network": "xdrive"`,
		`"security": "tls"`, `"finalmask": {}`, `"wsSettings": {}`, `"xdriveSettings": {}`) {
		configs = append(configs, fmt.Sprintf(`{"outbounds": [{"protocol": "freedom", "streamSettings": {%s}}]}`, s))
	}
	for _, app := range []string{"dns", "fakeDns", "api", "metrics", "observatory", "burstObservatory", "geodata"} {
		configs = append(configs, fmt.Sprintf(`{%q: {}}`, app))
	}
	configs = append(configs,
		`{"routing": {"balancers": [{"tag": "b", "selector": ["a"]}]}}`,
		`{"routing": {"rules": [{"outboundTag": "a", "domain": ["geosite:google"]}]}}`,
		`{"routing": {"rules": [{"outboundTag": "a", "ip": ["geoip:private"]}]}}`,
		`{"routing": {"script": "x"}}`,
	)
	for _, config := range configs {
		c, err := core.LoadConfig("json", strings.NewReader(config))
		if err == nil {
			_, err = core.New(c)
		}
		if err == nil || !strings.Contains(err.Error(), "not available in raskur-core") {
			t.Errorf("%s\n\tgot: %v", config, err)
		}
	}
}
