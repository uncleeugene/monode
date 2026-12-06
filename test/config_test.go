// Package test checks the node configurations of this project against
// motoss, which reads them: the examples must load, and node.reference.yaml
// must load and mention every setting motoss has.
package test

import (
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/uncleeugene/motoss/config"
	"gopkg.in/yaml.v3"
)

func load(t *testing.T, path string) *config.Config {
	t.Helper()
	c, err := config.Load(path)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	if _, err := c.Toss(); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return c
}

func TestNodeExample(t *testing.T) {
	c := load(t, "../examples/node.yaml")
	if c.Paths.Outbound != "/home/ftn/data/outbound/outbound" || len(c.Links) != 3 || len(c.EchoAreas) != 2 || !c.SearchIndex {
		t.Errorf("as motoss reads it: outbound %s, %d links, %d areas", c.Paths.Outbound, len(c.Links), len(c.EchoAreas))
	}
}

func TestPointExample(t *testing.T) {
	c := load(t, "../examples/point.yaml")
	if len(c.Links) != 1 || c.Links[0].Address != "2:9999/999" || c.Links[0].AutoCreate == nil || !*c.Links[0].AutoCreate {
		t.Errorf("the point's boss as motoss reads it: %+v", c.Links)
	}
	if c.System.Addresses[0] != "2:9999/999.1" {
		t.Errorf("address: %v", c.System.Addresses)
	}
}

// node.reference.yaml explains every setting: it must load, and every
// motoss key must be in it (as a setting or a commented one).
func TestNodeReference(t *testing.T) {
	data, err := os.ReadFile("../node.reference.yaml")
	if err != nil {
		t.Fatal(err)
	}
	load(t, "../node.reference.yaml")
	keys := map[string]bool{}
	collectKeys(reflect.TypeOf(config.Config{}), keys)
	for k := range keys {
		if !regexp.MustCompile(`(?m)^\s*(#\s*)?(- )?` + regexp.QuoteMeta(k) + `:`).Match(data) {
			t.Errorf("motoss's %q is not in node.reference.yaml", k)
		}
	}
}

func collectKeys(t reflect.Type, keys map[string]bool) {
	for t.Kind() == reflect.Ptr || t.Kind() == reflect.Slice || t.Kind() == reflect.Map {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return
	}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		tag := strings.Split(f.Tag.Get("yaml"), ",")
		if len(tag) > 1 && tag[1] == "inline" {
			collectKeys(f.Type, keys)
			continue
		}
		if tag[0] != "" && tag[0] != "-" {
			keys[tag[0]] = true
		}
		collectKeys(f.Type, keys)
	}
}

// The compose file must at least be YAML with the three services.
func TestCompose(t *testing.T) {
	data, err := os.ReadFile("../docker-compose.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var c struct {
		Services map[string]struct {
			Volumes []string `yaml:"volumes"`
		} `yaml:"services"`
	}
	if err := yaml.Unmarshal(data, &c); err != nil {
		t.Fatal(err)
	}
	if len(c.Services["momail"].Volumes) != 2 || len(c.Services["moread"].Volumes) != 2 || len(c.Services["avocado"].Volumes) != 2 {
		t.Errorf("services: %+v", c.Services)
	}
}
