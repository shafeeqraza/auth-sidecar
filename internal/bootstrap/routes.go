package bootstrap

import (
	"errors"
	"pmf-auth-sidecar/internal/policy"
	"regexp"
	"slices"
	"strings"
)

type object = map[string]any
type route = policy.Route

const jwtFilter = "envoy.filters.http.jwt_authn"

// Compile methods into one route table shared by JWT and both Lua filters.
func compileRoutes(list []route, dev bool) ([]object, error) {
	methods := map[string][]string{}
	var paths []string
	var routes []object
	for _, r := range list {
		health := r.Path == "/health/live" || r.Path == "/health/ready"
		if !r.Valid() || slices.Contains(methods[r.Path], r.Method) {
			return nil, errors.New("invalid route or public exception")
		}
		if !dev && !health && !r.Production {
			continue
		}
		mode := "protected"
		if r.Public {
			mode = "public"
		}
		if methods[r.Path] == nil {
			paths = append(paths, r.Path)
		}
		verbs := []string{r.Method}
		if r.Method == "GET" {
			verbs = append(verbs, "HEAD")
		}
		for _, method := range verbs {
			methods[r.Path] = append(methods[r.Path], method)
			routes = append(routes, buildRoute(r.Path, method, mode, ""))
		}
	}
	if len(paths) == 0 {
		return nil, errors.New("no enabled routes")
	}
	for _, p := range paths {
		routes = append(routes, buildRoute(p, "", "method", strings.Join(methods[p], ", ")))
	}
	routes = append(routes, buildRoute("", "", "missing", ""))
	return routes, nil
}

func buildRoute(path, method, mode, allow string) object {
	match := object{"path": path}
	if path == "" {
		match = object{"prefix": "/"}
	} else if strings.Contains(path, "{id}") {
		expr := strings.ReplaceAll(regexp.QuoteMeta(path), `\{id\}`, "[^/]+")
		match = object{"safe_regex": object{"regex": expr}}
	}
	if method != "" {
		match["headers"] = []object{{"name": ":method", "string_match": object{"exact": method}}}
	}
	item := object{"match": match, "route": object{"cluster": "api", "timeout": "20s"},
		"metadata": object{"filter_metadata": object{"pmf": object{"mode": mode, "allow": allow}}}}
	if mode == "protected" {
		item["typed_per_filter_config"] = object{jwtFilter: object{"@type": "type.googleapis.com/envoy.extensions.filters.http.jwt_authn.v3.PerRouteConfig", "requirement_name": "access"}}
	} else if mode != "public" {
		// A failed Lua callback must never turn a fallback into an upstream request.
		delete(item, "route")
		item["direct_response"] = object{"status": 404}
	}
	return item
}
