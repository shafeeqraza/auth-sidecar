package bootstrap

import (
	"errors"
	"strconv"
	"time"
)

type Timings struct {
	ConnectTimeout string // Upstream connection deadline
	HeaderTimeout  string // Request header deadline
	RequestTimeout string // Incoming request deadline
	RouteTimeout   string // Backend response deadline
	IdleTimeout    string // Inactive client lifetime
}

func loadTimings(get func(string) string) (Timings, error) {
	var t Timings
	for _, f := range []struct {
		key      string
		fallback string
		dst      *string
	}{
		{"CONNECT", "3s", &t.ConnectTimeout}, {"HEADER", "5s", &t.HeaderTimeout}, {"REQUEST", "30s", &t.RequestTimeout}, {"ROUTE", "20s", &t.RouteTimeout}, {"IDLE", "60s", &t.IdleTimeout},
	} {
		key := "ENVOY_" + f.key + "_TIMEOUT"
		raw := get(key)
		if raw == "" {
			raw = f.fallback
		}
		d, err := time.ParseDuration(raw)
		if err != nil || d < time.Millisecond || d > 24*time.Hour {
			return t, errors.New("invalid " + key)
		}
		*f.dst = strconv.FormatFloat(d.Seconds(), 'f', -1, 64) + "s"
	}
	return t, nil
}
