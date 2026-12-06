package test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	momail "github.com/uncleeugene/momail/config"
)

// momail must load the examples and the reference too: its part of each,
// with the links that have a mailer block.
func TestMomailLoads(t *testing.T) {
	for _, c := range []struct {
		path, address string
		links         int
	}{
		{"../examples/node.yaml", "2:9999/999", 3},
		{"../examples/point.yaml", "2:9999/999.1", 1},
		{"../node.reference.yaml", "2:5083/85", 5},
	} {
		cfg, err := momail.Load(c.path)
		if err != nil {
			t.Errorf("%s: %v", c.path, err)
			continue
		}
		if cfg.ParsedAddress.String() != c.address || len(cfg.Links) != c.links {
			t.Errorf("%s as momail reads it: %s, %d links", c.path, cfg.ParsedAddress, len(cfg.Links))
		}
	}
}

// The Tor, I2P and TLS settings of the README and the reference: momail takes
// them from the mailer section and a link's mailer block.
func TestMomailTorI2P(t *testing.T) {
	data, err := os.ReadFile("../examples/node.yaml")
	if err != nil {
		t.Fatal(err)
	}
	body := strings.Replace(string(data), "\nmailer:\n", "\nmailer:\n  tor_proxy: 127.0.0.1:9050\n  i2p_proxy: 127.0.0.1:4447\n  proxy_dial_timeout: 90\n  tls_port: 24553\n  tls_announce_port: 443\n", 1)
	if body == string(data) {
		t.Fatal("no mailer section in examples/node.yaml")
	}
	p := filepath.Join(t.TempDir(), "node.yaml")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := momail.Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.TorProxy != "127.0.0.1:9050" || cfg.I2PProxy != "127.0.0.1:4447" || cfg.ProxyDialTimeout != 90 || cfg.TLSPort != 24553 || cfg.TLSAnnouncePort != 443 {
		t.Errorf("proxies and TLS: %q %q %d %d", cfg.TorProxy, cfg.I2PProxy, cfg.ProxyDialTimeout, cfg.TLSPort)
	}
}
