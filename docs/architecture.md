# Auth Sidecar

The render command starts the bootstrap service. It loads deployment settings and public keys, applies the route policy, renders the Envoy configuration, validates the result and launches Envoy. Lua filters sanitize incoming headers and translate verified claims. Each consumer implements its own authorization.

## Follow startup and a request

1. [The command](../cmd/render/main.go) handles the Docker health probe or calls the bootstrap service.
2. [Settings](../internal/bootstrap/settings.go) reads environment variables, the JWKS and route files. [Route policy](../internal/policy/route.go) checks method, path and public access. Outside development, health routes remain available and protected methods require `"production":true`. This flag cannot expose a public greeting.
3. [Startup](../internal/bootstrap/envoy.go) renders the template and validates the file before launching Envoy. Its tests supply validation and launch functions to exercise failures.
4. [Header sanitization](../filters/sanitize.lua) runs before the native JWT filter. [Identity extraction](../filters/identity.lua) translates verified claims for the application. [The template](../config/envoy.yaml.tmpl) defines that order and configures mTLS.

## Trace a protected POST

The Go launcher runs once per container start. [Serve](../internal/bootstrap/envoy.go#L14) compiles the consumer routes, renders the template and validates it. [launch](../internal/bootstrap/exec_linux.go#L8) calls `syscall.Exec`, so the Envoy executable takes over the process. Put a breakpoint in the launcher to investigate startup. Use the filters and the request ID to follow live traffic.

| In execution order | What to look for |
| --- | --- |
| [Listener and HTTP connection manager](../config/envoy.yaml.tmpl#L8) | Envoy accepts TCP connections on 8001 and parses HTTP. The consumer publishes the host port separately. |
| [sanitize.lua](../filters/sanitize.lua#L11) | The request callback strips caller-supplied identity headers and consults the [compiled route metadata](../internal/bootstrap/routes.go#L55). A missing bearer credential on a protected path ends here with 401. |
| [JWT filter](../config/envoy.yaml.tmpl#L71) | The protected route selects the access requirement. Envoy verifies the JWT with the local public key and puts the header and payload in stream metadata. |
| [identity.lua](../filters/identity.lua#L31) | The second callback validates the verified claims, removes the bearer credential and supplies the principal type, ID and scopes. |
| [Router and api cluster](../config/envoy.yaml.tmpl#L92) | Envoy forwards the request to the configured upstream over mutual TLS. The consumer checks permissions and writes its response. |
| [Access log](../config/envoy.yaml.tmpl#L35) | Compare the request ID and status with the consumer log. The notification demo returns 403 for an authenticated sender without permission and 202 for an authorized POST. |

A periodic `GET /health/live` has its own request ID. Docker invokes [the health command](../cmd/render/main.go#L14) separately from the running proxy. The health command acts as an HTTP client.
