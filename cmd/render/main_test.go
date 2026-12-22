package main

import "testing"

func TestRoutes(t *testing.T) {
	health := route{"GET", "/health/live", true}
	api := route{"GET", "/a/{id}", false}
	for _, invalid := range []route{{"POST", "/", true}, {"GET", "/secret", true}, {"GET", "/../secret", false}, {"GET", "/a?path", false}, health} {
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
