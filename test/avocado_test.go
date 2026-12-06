package test

import (
	"os"
	"reflect"
	"regexp"
	"testing"

	avocado "github.com/uncleeugene/avocado/config"
)

// avocado, the BBS container, reads the bbs section of the same files:
// the examples and the reference must load, and the reference must
// mention every avocado setting.
func TestAvocado(t *testing.T) {
	for _, p := range []string{"../examples/node.yaml", "../examples/point.yaml", "../node.reference.yaml"} {
		c, err := avocado.Load(p)
		if err != nil {
			t.Fatalf("%s: %v", p, err)
		}
		if p != "../node.reference.yaml" && (c.DataDir != "/home/ftn/data/bbs" || c.Mailer.URL != "http://momail:8080" ||
			c.MessageBase == "" || c.Poke == "" || c.Address == "") {
			t.Errorf("%s as avocado reads it: %+v", p, c)
		}
	}
	data, err := os.ReadFile("../node.reference.yaml")
	if err != nil {
		t.Fatal(err)
	}
	keys := map[string]bool{}
	collectKeys(reflect.TypeOf(avocado.Config{}), keys)
	for k := range keys {
		if !regexp.MustCompile(`(?m)(^\s*(#\s*)?(- )?|[{,]\s*)` + regexp.QuoteMeta(k) + `:`).Match(data) {
			t.Errorf("avocado's %q is not in node.reference.yaml", k)
		}
	}
}
