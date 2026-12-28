package bootstrap

import (
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"time"
)

type options struct {
	Timings
	Host, Issuer, Audience, Kid string
	Port, Limit                 int
	Age, Skew                   int64
	Routes                      []object
}

var nameRE = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)

func settings() (options, error) {
	return loadSettings(os.Getenv, os.ReadFile)
}

func loadSettings(getenv func(string) string, readFile func(string) ([]byte, error)) (options, error) {
	var c options
	env := getenv("APP_ENV")
	if env != "development" && env != "production" {
		return c, errors.New("invalid APP_ENV")
	}
	u, err := url.Parse(getenv("UPSTREAM_URL"))
	if err != nil || u.Scheme != "https" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || !nameRE.MatchString(u.Hostname()) {
		return c, errors.New("expected HTTPS upstream with a DNS name and port")
	}
	c.Host = u.Hostname()
	c.Port, _ = strconv.Atoi(u.Port())
	c.Issuer = getenv("JWT_ISSUER")
	c.Audience = getenv("JWT_AUDIENCE")
	c.Kid = getenv("JWT_KEY_ID")
	c.Limit, _ = strconv.Atoi(getenv("JWT_MAX_HEADER_BYTES"))
	age, e1 := time.ParseDuration(getenv("JWT_MAX_LIFETIME"))
	skew, e2 := time.ParseDuration(getenv("JWT_CLOCK_SKEW"))
	if c.Port <= 0 || c.Port > 65535 || !nameRE.MatchString(c.Issuer) || !nameRE.MatchString(c.Audience) || !nameRE.MatchString(c.Kid) ||
		c.Limit <= 0 || c.Limit > 16384 || e1 != nil || e2 != nil || age <= 0 || age%time.Second != 0 || skew <= 0 || skew >= age || skew%time.Second != 0 {
		return c, errors.New("invalid port or JWT settings")
	}
	c.Age, c.Skew = int64(age/time.Second), int64(skew/time.Second)
	keys, err := readFile("/etc/pmf/jwks.json")
	if err != nil {
		return c, err
	}
	if err = checkKey(keys, c.Kid); err != nil {
		return c, err
	}
	routes, err := readFile("/etc/pmf/routes.json")
	if err != nil {
		return c, err
	}
	var list []route
	if err = json.Unmarshal(routes, &list); err != nil {
		return c, err
	}
	c.Timings, err = loadTimings(getenv)
	if err != nil {
		return c, err
	}
	c.Routes, err = compileRoutes(list, env == "development")
	for _, item := range c.Routes {
		if route, ok := item["route"].(object); ok {
			route["timeout"] = c.RouteTimeout
		}
	}
	return c, err
}
