# PMF authentication sidecar

See the [technical design](docs/technical-design.md) for the request flow, identity headers, route policy and deployment limits.

One Linux image verifies access tokens for HTTP services in any language. Each replica gets its own Envoy instance, expected audience, route list and mTLS identity. All runtime JWT verification lives here. Backends implement their own permissions and data ownership.

**1.2.0** reads gateway durations once at startup. Recreate Envoy after changing its environment. Existing deployments inherit the original defaults. Use a positive Go duration between 1 ms and 24 hours.

| Setting | Default | Purpose |
| --- | --- | --- |
| `ENVOY_CONNECT_TIMEOUT` | 3s | Connect to the upstream |
| `ENVOY_HEADER_TIMEOUT` | 5s | Receive request headers |
| `ENVOY_REQUEST_TIMEOUT` | 30s | Receive the complete request |
| `ENVOY_ROUTE_TIMEOUT` | 20s | Wait for the upstream response |
| `ENVOY_IDLE_TIMEOUT` | 60s | Close idle connections |

**1.1.0** keeps production routes limited to health paths unless a protected method explicitly sets `"production":true`. The notification POST and four authenticated inbox routes opt in. Public business routes remain prohibited. The development issuer, local CA and static signing key must stay out of production.

Follow [a notification POST from port 8001 to the Go response](https://github.com/shafeeqraza/go-notification-microservice/blob/main/docs/request-walkthrough.md). With both checkouts available offline, open `../notification-service/docs/request-walkthrough.md`. For the sidecar alone, start with [the filter execution order](docs/architecture.md#trace-a-protected-post).

## Build and verify

Run from this directory with Go 1.27.4, Python 3.10+ and Docker Compose using Linux containers. Integration tests expect the sibling `../notification-service` checkout. The image itself builds independently.

```sh
go test ./...
go vet ./...
docker build -t pmf-auth-sidecar:1.2.0 .
python tests/run.py
```

The harness builds the Go API and test tools. It creates temporary keys, uses isolated Compose networks and a random loopback port, and runs the same image ID with a Go API and a small Python API. It exercises credentials, header handling, service permissions, mTLS, errors, timeouts and production route isolation. It tears down the test project and generated keys. The harness starts its own temporary PostgreSQL 17 database and checks recovery without a broker.

## Add a consumer

1. Use the tested sidecar image in the consumer's deployment. Set the parameters below and give the API a private DNS name. Bind only Envoy's 8001 to a host loopback port for local development. No Envoy admin listener is configured.
2. Mount `routes.json`, `jwks.json`, `ca.crt`, `client.crt` and `client.key` individually under `/etc/pmf` read-only. Default UID and GID are 10001. The issuer's signing key and the CA private key stay out of the runtime. See the [second consumer](tests/compose.yaml) and its [routes](tests/fixtures/routes.json).
3. Serve the API privately over TLS 1.3 with its own certificate matching the configured DNS host. Require a verified client certificate from the configured CA with an exact service-specific URI SAN. Reject other client identities even when the CA matches. See [Python handler](tests/fixtures/api.py).
4. Require exactly one `X-PMF-Principal-Type` (`user` or `service`) and `X-PMF-Principal-ID` after authenticating the sidecar. Treat absent `X-PMF-Scopes` as no grants. Reject malformed or duplicate identity fields. Authorize operations using exact scope names and enforce ownership. Preserve `X-Request-ID` for correlation.
5. Add a positive test, wrong-audience test, missing-permission test and swapped-certificate test. Check the consumer's container uses the same sidecar image ID as other deployments. Keep the filters and renderer in this project.

| Environment setting | Example |
| --- | --- |
| APP_ENV | development |
| UPSTREAM_URL | https://okr-service:8101 |
| JWT_ISSUER | pmf-auth-dev |
| JWT_AUDIENCE | okr-service |
| JWT_KEY_ID | pmf-auth-dev-01 |
| JWT_MAX_LIFETIME | 15m |
| JWT_CLOCK_SKEW | 30s |
| JWT_MAX_HEADER_BYTES | 4096 |

Use service DNS names, positive whole-second durations and a single local RSA-3072 public signing JWK (RS256, exponent 65537). Supply a fresh JWKS and restart to change keys. The renderer validates input and runs Envoy configuration validation before serving. It writes the bootstrap to a private temporary file. Keep `/tmp` writable.

The ordered route list supports exact paths and a single-segment `{id}` placeholder. List exact routes first. A GET route includes HEAD. Public routes are restricted to the two health paths and the development root. An omitted `public` defaults to false. Unmatched routes and methods return 404 and 405.

## Request handling

The first filter strips internal headers and bounds bearer credentials. Envoy verifies the signature and registered claims against the local JWKS. The second filter uses verified metadata to check the contract, including `typ=JWT`, key ID and issuance lifetime, and exports only verified identity fields. Subject IDs support ASCII letters, digits, dot, underscore, hyphen and @. The upstream receives no bearer token. Authorization decisions belong to the API.

Configure the client with a token for its destination audience. Return 401 for missing or invalid credentials, 403 for insufficient permissions, 503 for unavailable upstreams and 504 for timeouts. Preserve POST idempotency keys and let the calling application own retries.

## Release and rollback

Build once in the release job and pass `SIDECAR_IMAGE` to the test harness to check the exact candidate. After review, tag that same artifact with its semantic version, publish through the approved registry and pin the registry digest in each deployment. A local image ID is distinct from a registry manifest digest. Roll out to one replica first, compare readiness, latency and authentication errors, and restore the previous digest with its matching config and keys if needed. Use a major version for incompatible changes to the header or trust contract.

Future production work includes managed certificates, remote JWKS refresh and rotation tests, audience-specific tokens from the Auth Service and possible ML-DSA integration. Preserve the same application identity headers.


See the [architecture](docs/architecture.md), [contributor rules](AGENTS.md) and [test results](test.md).
