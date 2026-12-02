package test

import (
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
