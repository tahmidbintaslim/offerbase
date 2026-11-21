package server

import (
	"bufio"
	"os"
	"slices"
	"strings"
	"testing"
)

// specRoutes reads "METHOD /path" pairs from api/openapi.yaml: path keys at 2-space
// indent under "paths:", HTTP method keys at 4-space indent.
func specRoutes(t *testing.T) []string {
	f, err := os.Open("../../api/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var routes []string
	var path string
	inPaths := false
	methods := map[string]bool{"get": true, "post": true, "put": true, "patch": true, "delete": true}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		switch {
		case line == "paths:":
			inPaths = true
		case inPaths && len(line) > 0 && line[0] != ' ':
			inPaths = false
		case inPaths && strings.HasPrefix(line, "  /"):
			path = strings.TrimSuffix(strings.TrimSpace(line), ":")
		case inPaths && strings.HasPrefix(line, "    ") && !strings.HasPrefix(line, "     "):
			if m := strings.TrimSuffix(strings.TrimSpace(line), ":"); methods[m] {
				routes = append(routes, strings.ToUpper(m)+" "+path)
			}
		}
	}
	return routes
}

func TestRoutesMatchSpec(t *testing.T) {
	_, code, _ := New(Config{})
	spec := specRoutes(t)
	for _, r := range code {
		if !slices.Contains(spec, r) {
			t.Errorf("route %q is not in api/openapi.yaml", r)
		}
	}
	for _, r := range spec {
		if !slices.Contains(code, r) {
			t.Errorf("api/openapi.yaml has %q but the server does not", r)
		}
	}
	if len(spec) == 0 {
		t.Fatal("parsed no routes from spec")
	}
}
