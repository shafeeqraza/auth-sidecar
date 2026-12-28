package bootstrap

import "testing"

func TestEnvoyTimings(t *testing.T) {
	values := map[string]string{}
	get := func(k string) string { return values[k] }
	got, err := loadTimings(get)
	if err != nil || got != (Timings{"3s", "5s", "30s", "20s", "60s"}) {
		t.Fatal(got, err)
	}
	for _, name := range []string{"CONNECT", "HEADER", "REQUEST", "ROUTE", "IDLE"} {
		k := "ENVOY_" + name + "_TIMEOUT"
		values[k] = "0s"
		if _, err := loadTimings(get); err == nil {
			t.Fatal(k)
		}
		values[k] = "1500ms"
	}
	got, err = loadTimings(get)
	if err != nil || got != (Timings{"1.5s", "1.5s", "1.5s", "1.5s", "1.5s"}) {
		t.Fatal(got, err)
	}
}
