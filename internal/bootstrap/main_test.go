package bootstrap

import "testing"

func TestRoutes(t *testing.T) {
	health := route{Method: "GET", Path: "/health/live", Public: true}
	api := route{Method: "GET", Path: "/a/{id}", Public: false}
	for _, invalid := range []route{{Method: "POST", Path: "/", Public: true}, {Method: "GET", Path: "/secret", Public: true}, {Method: "GET", Path: "/../secret", Public: false}, {Method: "GET", Path: "/a?path", Public: false}, health} {
		if _, err := compileRoutes([]route{health, invalid}, true); err == nil {
			t.Errorf("accepted %+v", invalid)
		}
	}
	for _, dev := range []bool{true, false} {
		routes, err := compileRoutes([]route{api, health}, dev)
		if err != nil {
			t.Fatal(err)
		}
		count := 0
		for _, r := range routes {
			if r["typed_per_filter_config"] != nil {
				count++
			}
		}
		if dev && count != 2 || !dev && count != 0 {
			t.Fatal("wrong protected routes", count)
		}
	}
}
