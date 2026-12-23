package policy

import "testing"

func TestRoutePolicy(t *testing.T) {
	for _, tc := range []struct {
		name  string
		route Route
		valid bool
	}{
		{"unsupported_method", Route{Method: "TRACE", Path: "/"}, false}, {"malformed_path", Route{Method: "GET", Path: "/../x"}, false}, {"public_health", Route{Method: "GET", Path: "/health/live", Public: true}, true}, {"public_business", Route{Method: "GET", Path: "/inbox", Public: true}, false}, {"protected_business", Route{Method: "POST", Path: "/inbox"}, true}} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.route.Valid() != tc.valid {
				t.Fatal("unexpected route policy")
			}
		})
	}
}
