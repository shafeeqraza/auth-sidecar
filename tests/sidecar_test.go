//go:build integration

package tests

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

const inbox = "http://envoy:8001/api/v1/notifications"
const objectives = "http://okr-envoy:8001/api/v1/objectives"

func TestMain(m *testing.M) {
	marker, err := os.ReadFile("/keys/test-project")
	if err != nil || !strings.HasPrefix(string(marker), "pmf-auth-test-") || string(marker) != os.Getenv("PMF_TEST_PROJECT") {
		println("Use python tests/run.py to create an isolated test project")
		os.Exit(1)
	}
	os.Exit(m.Run())
}

func loadKey(t *testing.T) *rsa.PrivateKey {
	data, err := os.ReadFile("/keys/jwt/auth-private.pem")
	if err != nil {
		t.Fatal(err)
	}
	block, _ := pem.Decode(data)
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	return key.(*rsa.PrivateKey)
}

type fields map[string]any

func part(t *testing.T, m fields) string {
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

// Only synthetic credentials and test keys enter this container.
func sign(t *testing.T, key *rsa.PrivateKey, overrides fields) string {
	now := time.Now().Unix()
	h := fields{"alg": "RS256", "kid": "pmf-auth-dev-01", "typ": "JWT"}
	c := fields{"iss": "pmf-auth-dev", "aud": "notification-service", "iat": now, "exp": now + 900, "sub": "user:u-42", "scope": "notifications:read notifications:update"}
	for name, v := range overrides {
		dest := c
		if _, ok := h[name]; ok {
			dest = h
		}
		if v == nil {
			delete(dest, name)
		} else {
			dest[name] = v
		}
	}
	data := part(t, h) + "." + part(t, c)
	sum := sha256.Sum256([]byte(data))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		t.Fatal(err)
	}
	return "Bearer " + data + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func call(t *testing.T, method, path, auth, body string, want int, headers ...string) string {
	t.Helper()
	req, err := http.NewRequest(method, path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	req.Header.Set("X-Request-ID", "integration-04")
	for i := 0; i < len(headers); i += 2 {
		req.Header.Add(headers[i], headers[i+1])
	}
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != want {
		t.Errorf("%s %s got %d want %d", method, path, resp.StatusCode, want)
	}
	if resp.Header.Get("X-Request-ID") != "integration-04" {
		t.Error("correlation ID lost")
	}
	if want == 401 && resp.Header.Get("WWW-Authenticate") != "Bearer" {
		t.Error("missing bearer challenge")
	}
	if want >= 400 {
		var out struct {
			Code      string
			RequestID string `json:"request_id"`
		}
		if json.Unmarshal(data, &out) != nil || out.Code == "" || out.RequestID != "integration-04" || strings.Contains(string(data), "u-42") {
			t.Errorf("invalid error contract for %d", want)
		}
	}
	return string(data)
}

func TestConsumers(t *testing.T) {
	key := loadKey(t)
	user := sign(t, key, nil)
	sender := sign(t, key, fields{"sub": "service:okr-service", "scope": "notifications:send"})
	other := sign(t, key, fields{"aud": "okr-service", "scope": "objectives:read"})
	for _, tc := range []struct {
		method, path  string
		user, service int
	}{
		{"GET", "", 200, 403}, {"GET", "/unread-count", 200, 403}, {"PATCH", "/123/read", 400, 403}, {"PATCH", "/read-all", 400, 403}, {"POST", "", 403, 415},
	} {
		call(t, tc.method, inbox+tc.path, user, "", tc.user)
		call(t, tc.method, inbox+tc.path, sender, "", tc.service)
	}
	call(t, "GET", inbox, sign(t, key, fields{"aud": []string{"another", "notification-service"}}), "", 200)
	call(t, "GET", inbox, sign(t, key, fields{"scope": "notifications:read-all"}), "", 403)
	call(t, "GET", inbox, other, "", 401)
	call(t, "GET", objectives, user, "", 401)
	call(t, "GET", inbox, user, "", 200, "X-PMF-Principal-Type", "service", "X-PMF-Principal-ID", "other")
	call(t, "POST", inbox, sender, `{"source_service":"other"}`, 400, "Content-Type", "application/json", "Idempotency-Key", "invalid")
	call(t, "POST", inbox, user, "", 403, "X-PMF-Principal-Type", "service", "X-PMF-Principal-ID", "okr-service", "X-PMF-Scopes", "notifications:send")
	call(t, "POST", inbox, sender, strings.Repeat("a", 65537), 413)
	created := call(t, "POST", inbox, sender, `{"recipient_id":"u-42","subject":"Title","body":"hello","channels":[],"type":"example"}`, 202, "Idempotency-Key", "abc", "Content-Type", "application/json")
	var receipt struct {
		ID string `json:"notification_id"`
	}
	var page struct {
		Cutoff string `json:"cutoff"`
	}
	if json.Unmarshal([]byte(created), &receipt) != nil || receipt.ID == "" ||
		json.Unmarshal([]byte(call(t, "GET", inbox, user, "", 200)), &page) != nil || page.Cutoff == "" {
		t.Fatal("missing notification ID or inbox cutoff")
	}
	path := inbox + "/" + receipt.ID + "/read"
	call(t, "PATCH", path, sign(t, key, fields{"sub": "user:other"}), "", 404)
	call(t, "PATCH", path, user, "", 200)
	body, err := json.Marshal(page)
	if err != nil {
		t.Fatal(err)
	}
	call(t, "PATCH", inbox+"/read-all", user, string(body), 200, "Content-Type", "application/json")
	call(t, "POST", inbox, sign(t, key, fields{"sub": "service:unknown", "scope": "notifications:send"}), "", 403)
	call(t, "POST", inbox, sign(t, key, fields{"sub": "service:okr-service", "scope": "notifications:send-other"}), "", 403)
	call(t, "GET", inbox, sign(t, key, fields{"scope": nil}), "", 403)
	call(t, "GET", inbox+"?user_id=other", user, "", 400)
	result := call(t, "GET", objectives+"?a=1", other, "", 200, "X-PMF-Principal-ID", "forged", "X-PMF-Fake", "forged", "X-PMF-Scopes", "bad", "Idempotency-Key", "abc")
	var m map[string]string
	if json.Unmarshal([]byte(result), &m) != nil || m["id"] != "u-42" || m["key"] != "abc" || m["path"] != "/api/v1/objectives?a=1" {
		t.Error("identity or request fields lost")
	}
	call(t, "GET", "http://envoy:8001/health/live", "", "", 200)
	call(t, "PUT", inbox, "", "", 405)
	call(t, "GET", "http://envoy:8001/missing", "", "", 404)
}

func TestSingleAttempt(t *testing.T) {
	key := loadKey(t)
	token := sign(t, key, fields{"aud": "okr-service", "scope": "objectives:read"})
	call(t, "GET", "http://okr-envoy:8001/health/live", token, "", 200, "X-PMF-Principal-ID", "spoof")
	count := func() string {
		var m map[string]string
		if err := json.Unmarshal([]byte(call(t, "GET", objectives, token, "", 200)), &m); err != nil {
			t.Fatal(err)
		}
		return m["attempts"]
	}
	before, _ := strconv.Atoi(count())
	postToken := sign(t, key, fields{"aud": "okr-service", "scope": "objectives:write"})
	req, _ := http.NewRequest("POST", objectives, nil)
	req.Header.Set("x-envoy-retry-on", "5xx")
	req.Header.Set("Authorization", postToken)
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 503 || count() != strconv.Itoa(before+1) {
		t.Fatal("expected exactly one upstream attempt")
	}
}

func TestBadCredentials(t *testing.T) {
	key := loadKey(t)
	now := time.Now().Unix()
	cases := map[string]fields{
		"issuer": {"iss": "other"}, "missing issuer": {"iss": nil}, "missing aud": {"aud": nil}, "missing sub": {"sub": nil}, "missing iat": {"iat": nil}, "missing exp": {"exp": nil},
		"expired": {"iat": now - 300, "exp": now - 60}, "future": {"iat": now + 90}, "nbf": {"nbf": now + 90}, "bad order": {"exp": now},
		"overlong": {"iat": now - 3300, "exp": now + 300}, "bad subject": {"sub": "user:other:123"}, "legacy": {"sub": "u-42"},
		"kid": {"kid": "other"}, "missing kid": {"kid": nil}, "bad type": {"typ": "other"}, "algorithm": {"alg": "HS256"}, "scope": {"scope": []string{"notifications:read"}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) { call(t, "GET", inbox, sign(t, key, c), "", 401) })
	}
	auth := sign(t, key, nil)
	badKey, err := rsa.GenerateKey(rand.Reader, 3072)
	if err != nil {
		t.Fatal(err)
	}
	call(t, "GET", inbox, sign(t, badKey, nil), "", 401)
	call(t, "GET", inbox, "", "", 401, "X-PMF-Principal-Type", "user", "X-PMF-Principal-ID", "u-42", "X-PMF-Scopes", "notifications:read")
	call(t, "GET", inbox, auth, "", 401, "Authorization", auth)
	for _, raw := range []string{"Basic test", "Bearer abc", "Bearer eyJhbGciOiJub25lIn0.e30.", "Bearer " + strings.Repeat("x", 4097)} {
		call(t, "GET", inbox, raw, "", 401)
	}
	call(t, "GET", inbox, sign(t, key, fields{"iat": now - 100, "exp": now - 10}), "", 200)
}

func TestUpstreamDeadline(t *testing.T) {
	token := sign(t, loadKey(t), fields{"aud": "okr-service", "scope": "objectives:read"})
	req, _ := http.NewRequest("GET", objectives+"?delay=1", nil)
	req.Header.Set("Authorization", token)
	resp, err := (&http.Client{Timeout: 27 * time.Second}).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out struct{ Code string }
	if resp.StatusCode != 504 || json.NewDecoder(resp.Body).Decode(&out) != nil || out.Code != "gateway_timeout" {
		t.Fatal("missing timeout response", resp.StatusCode)
	}
}

func TestPrivateListener(t *testing.T) {
	roots := x509.NewCertPool()
	ca, _ := os.ReadFile("/keys/ca/ca.crt")
	if !roots.AppendCertsFromPEM(ca) {
		t.Fatal("CA")
	}
	for _, name := range []string{"none", "wrong", "valid", "plaintext", "wrong-server", "untrusted", "expired", "expired-client"} {
		t.Run(name, func(t *testing.T) {
			cfg := &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS13}
			url := "https://notification-service:8101/health/live"
			if name == "plaintext" {
				url = "http://notification-service:8101/health/live"
			}
			if name != "none" {
				service := "notification-service"
				if name == "wrong" {
					service = "okr-service"
				}
				base := "/keys/" + service + "/client"
				cert, err := tls.LoadX509KeyPair(base+".crt", base+".key")
				if err != nil {
					t.Fatal(err)
				}
				if name == "expired-client" {
					b, err := os.ReadFile("/keys/ca/ca.key")
					if err != nil {
						t.Fatal(err)
					}
					pk, _ := pem.Decode(b)
					caKey, err := x509.ParsePKCS8PrivateKey(pk.Bytes)
					if err != nil {
						t.Fatal(err)
					}
					block, _ := pem.Decode(ca)
					issuer, err := x509.ParseCertificate(block.Bytes)
					if err != nil {
						t.Fatal(err)
					}
					leaf, err := x509.ParseCertificate(cert.Certificate[0])
					if err != nil {
						t.Fatal(err)
					}
					leaf.NotBefore = time.Now().Add(-2 * time.Hour)
					leaf.NotAfter = time.Now().Add(-time.Hour)
					cert.Certificate[0], err = x509.CreateCertificate(rand.Reader, leaf, issuer, leaf.PublicKey, caKey)
					if err != nil {
						t.Fatal(err)
					}
					cert.Leaf = nil
				}
				cfg.Certificates = []tls.Certificate{cert}
			}
			if name == "wrong-server" {
				cfg.ServerName = "okr-service"
			}
			if name == "untrusted" {
				cfg.RootCAs = x509.NewCertPool()
			}
			if name == "expired" {
				cfg.Time = func() time.Time { return time.Now().AddDate(2, 0, 0) }
			}
			c := http.Client{Timeout: 4 * time.Second, Transport: &http.Transport{TLSClientConfig: cfg}}
			resp, err := c.Get(url)
			if err != nil {
				if name == "valid" {
					t.Fatal(err)
				}
				return
			}
			resp.Body.Close()
			if name == "valid" && resp.StatusCode == 200 {
				return
			}
			if name == "plaintext" && resp.StatusCode == 400 {
				return
			}
			t.Fatalf("unexpected TLS result: %d", resp.StatusCode)
		})
	}
}
