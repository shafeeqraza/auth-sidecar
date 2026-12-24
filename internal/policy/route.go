package policy

import (
	"regexp"
	"slices"
	"strings"
)

// Route describes one method and path exposed by a consumer.
type Route struct {
	Method     string `json:"method"`
	Path       string `json:"path"`
	Public     bool   `json:"public"`
	Production bool   `json:"production,omitempty"`
}

var pathRE = regexp.MustCompile(`^/(([a-zA-Z0-9._~-]+|\{id\})(/([a-zA-Z0-9._~-]+|\{id\}))*)?$`)

// Valid checks the path, method and public route contract.
func (r Route) Valid() bool {
	if !pathRE.MatchString(r.Path) || strings.Contains(r.Path+"/", "/./") || strings.Contains(r.Path+"/", "/../") {
		return false
	}
	if !slices.Contains([]string{"GET", "POST", "PATCH", "PUT", "DELETE", "OPTIONS"}, r.Method) {
		return false
	}
	if !r.Public {
		return true
	}
	return !r.Production && r.Method == "GET" && slices.Contains([]string{"/", "/health/live", "/health/ready"}, r.Path)
}
