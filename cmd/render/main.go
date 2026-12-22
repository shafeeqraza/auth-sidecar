// Command render validates deployment inputs, renders the bootstrap and execs Envoy.
package main

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"

	"log"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"text/template"
	"time"
)

type object = map[string]any
type route struct {
	Method string `json:"method"`
	Path   string `json:"path"`
	Public bool   `json:"public"`
}

type options struct {
	Host, Issuer, Audience, Kid string
	Port, Limit                 int
	Age, Skew                   int64
	Routes                      []object
}

const jwtFilter = "envoy.filters.http.jwt_authn"

var pathRE = regexp.MustCompile(`^/(([a-zA-Z0-9._~-]+|\{id\})(/([a-zA-Z0-9._~-]+|\{id\}))*)?$`)
var nameRE = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)

// Compile methods into one route table shared by JWT and both Lua filters.
func compileRoutes(list []route, dev bool) ([]object, error) {
	methods := map[string][]string{}
	var paths []string
	var routes []object
	add := func(path, method, mode, allow string) {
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
		routes = append(routes, item)
	}
	for _, r := range list {
		health := r.Path == "/health/live" || r.Path == "/health/ready"
		if !pathRE.MatchString(r.Path) || strings.Contains(r.Path+"/", "/./") || strings.Contains(r.Path+"/", "/../") ||
			!slices.Contains([]string{"GET", "POST", "PATCH", "PUT", "DELETE", "OPTIONS"}, r.Method) ||
			slices.Contains(methods[r.Path], r.Method) || r.Public && (r.Method != "GET" || !(health || r.Path == "/")) {
			return nil, errors.New("invalid route or public exception")
		}
		if !dev && !health {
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
			add(r.Path, method, mode, "")
		}
	}
	if len(paths) == 0 {
		return nil, errors.New("no enabled routes")
	}
	for _, p := range paths {
		add(p, "", "method", strings.Join(methods[p], ", "))
	}
	add("", "", "missing", "")
	return routes, nil
}

func checkKey(data []byte, kid string) error {
	var set struct {
		Keys []struct{ Kid, Kty, Use, Alg, N, E string }
	}
	if json.Unmarshal(data, &set) != nil || len(set.Keys) != 1 {
		return errors.New("expected one public JWK")
	}
	k := set.Keys[0]
	n, err := base64.RawURLEncoding.DecodeString(k.N)
	if err != nil || new(big.Int).SetBytes(n).BitLen() != 3072 || k.E != "AQAB" || k.Use != "sig" || k.Kty != "RSA" || k.Alg != "RS256" || k.Kid != kid {
		return errors.New("invalid RS256 verification key")
	}
	return nil
}

func settings() (options, error) {
	var c options
	env := os.Getenv("APP_ENV")
	if env != "development" && env != "production" {
		return c, errors.New("invalid APP_ENV")
	}
	u, err := url.Parse(os.Getenv("UPSTREAM_URL"))
	if err != nil || u.Scheme != "https" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || !nameRE.MatchString(u.Hostname()) {
		return c, errors.New("expected HTTPS upstream with a DNS name and port")
	}
	c.Host = u.Hostname()
	c.Port, _ = strconv.Atoi(u.Port())
	c.Issuer = os.Getenv("JWT_ISSUER")
	c.Audience = os.Getenv("JWT_AUDIENCE")
	c.Kid = os.Getenv("JWT_KEY_ID")
	c.Limit, _ = strconv.Atoi(os.Getenv("JWT_MAX_HEADER_BYTES"))
	age, e1 := time.ParseDuration(os.Getenv("JWT_MAX_LIFETIME"))
	skew, e2 := time.ParseDuration(os.Getenv("JWT_CLOCK_SKEW"))
	if c.Port <= 0 || c.Port > 65535 || !nameRE.MatchString(c.Issuer) || !nameRE.MatchString(c.Audience) || !nameRE.MatchString(c.Kid) ||
		c.Limit <= 0 || c.Limit > 16384 || e1 != nil || e2 != nil || age <= 0 || age%time.Second != 0 || skew <= 0 || skew >= age || skew%time.Second != 0 {
		return c, errors.New("invalid port or JWT settings")
	}
	c.Age, c.Skew = int64(age/time.Second), int64(skew/time.Second)
	keys, err := os.ReadFile("/etc/pmf/jwks.json")
	if err != nil {
		return c, err
	}
	if err = checkKey(keys, c.Kid); err != nil {
		return c, err
	}
	routes, err := os.ReadFile("/etc/pmf/routes.json")
	if err != nil {
		return c, err
	}
	var list []route
	if err = json.Unmarshal(routes, &list); err != nil {
		return c, err
	}
	c.Routes, err = compileRoutes(list, env == "development")
	return c, err
}

func serve() error {
	c, err := settings()
	if err != nil {
		return err
	}
	funcs := template.FuncMap{"json": func(v any) (string, error) { b, e := json.Marshal(v); return string(b), e }}
	t, err := template.New("envoy.yaml.tmpl").Funcs(funcs).ParseFiles("/opt/pmf/config/envoy.yaml.tmpl")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp("/tmp", "bootstrap-*.yaml")
	if err != nil {
		return err
	}
	if err = errors.Join(t.Execute(f, c), f.Close()); err != nil {
		return err
	}
	os.Setenv("PMF_AGE_SECONDS", strconv.FormatInt(c.Age, 10))
	os.Setenv("PMF_SKEW_SECONDS", strconv.FormatInt(c.Skew, 10))
	const envoy = "/usr/local/bin/envoy"
	args := []string{"-c", f.Name(), "--concurrency", "2", "--log-level", "warning"}
	validate := exec.Command(envoy, append(args, "--mode", "validate")...)
	validate.Stderr = os.Stderr
	if err = validate.Run(); err != nil {
		return err
	}
	return launch(envoy, args)
}

func main() {
	if len(os.Args) == 2 && os.Args[1] == "health" {
		client := http.Client{Timeout: 3 * time.Second, Transport: &http.Transport{DialContext: (&net.Dialer{Timeout: time.Second}).DialContext}}
		resp, err := client.Get("http://127.0.0.1:8001/health/live")
		if err != nil || resp.StatusCode != 200 {
			os.Exit(1)
		}
		resp.Body.Close()
		return
	}
	if err := serve(); err != nil {
		log.Fatal(fmt.Errorf("sidecar startup: %w", err))
	}
}
