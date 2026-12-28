# Auth sidecar technical design

Envoy authenticates requests. The API decides which operations and records the caller can access.

## Architecture and trade-offs

The **sidecar pattern** pairs each API replica with its own stateless Envoy proxy. A Go launcher validates route policy and configuration at startup. Envoy and its Lua filters handle live requests. The same image serves Go and Python APIs with separate audiences, routes and certificates.

| Decision | Benefit | Trade-off |
| --- | --- | --- |
| Deploy Envoy per replica | Services share one authentication implementation across languages. | Each replica needs proxy resources and an extra network hop. A failed proxy makes that replica unreachable. |
| Verify JWTs with one local public key | Requests can continue while the issuer is unavailable. | Key rotation requires coordinated restarts. The proxy cannot check individual token revocations in real time. |
| Forward verified identity over mutual TLS | APIs receive consistent identity fields without handling bearer tokens. | Each API must verify its assigned sidecar certificate. Operators must renew certificates and maintain trust settings. |
| Keep authorization in each API | Services can check ownership against their own data. | Each service must implement and test scope and ownership checks. |

If key rotation needs overlapping keys or faster rollout, revisit the single-key design. Remote key refresh would also need a policy for cached keys during issuer outages.

## Request flow

The notification deployment uses HTTP on loopback port 8001 and a private API on port 8101. Mutual TLS protects the connection from Envoy to the API.

```mermaid
sequenceDiagram
    accTitle: Authentication and API authorization
    accDescr: Envoy verifies a bearer token locally and forwards verified identity over mutual TLS. The API checks permissions and ownership.
    participant C as Caller
    participant E as Envoy
    participant A as Private API
    C->>E: Request with bearer token
    E->>E: Match route and strip untrusted headers
    E->>E: Verify token and claims
    alt Invalid credentials
        E-->>C: 401 Unauthorized
    else Verified identity
        E->>A: Principal and scopes over mutual TLS
        A->>A: Check permissions and ownership
        A-->>E: Application response
        E-->>C: Response with request ID
    end
```

## Startup and routes

The [Go launcher](../internal/bootstrap/envoy.go) renders the [Envoy configuration](../config/envoy.yaml.tmpl) from environment settings, routes and an RSA-3072 public key. Invalid settings stop startup.

- Each service configures its own HTTPS upstream, JWT audience, routes and client certificate.
- [Route rules](../internal/policy/route.go) support exact paths and single-segment `{id}` placeholders. List exact paths first. GET includes HEAD.
- Only `/health/live` and `/health/ready` can be public in production. The public root is development-only. Production business routes require `"production": true` and a valid token.

## Identity contract

1. The [first filter](../filters/sanitize.lua) strips caller-supplied identity and proxy headers, validates or replaces `X-Request-ID` and requires one bounded bearer credential on protected routes.
2. Envoy and the [identity filter](../filters/identity.lua) check the RS256 signature, issuer, audience, key ID, JWT type, timestamps, lifetime, subject and scope format. Public routes skip token verification.
3. Envoy removes the bearer token. For protected routes it forwards `X-PMF-Principal-Type` (`user` or `service`), `X-PMF-Principal-ID` and optional `X-PMF-Scopes`. Missing scopes grant no permissions.
4. Envoy checks the API certificate's DNS name. The API verifies the trusted client certificate and exact sidecar URI before accepting identity headers. Both use TLS 1.3.

## Failures and operations

| Status | Meaning |
| --- | --- |
| 401 / 403 | Missing or invalid credentials / API permission denied |
| 404 / 405 | Unknown path / unsupported method |
| 503 / 504 | Upstream unavailable / gateway timeout |

Envoy defaults to 256 connections, 3 seconds to connect and a 20-second route timeout. The caller owns retries and must reuse the original POST idempotency key. Access logs record request ID, status, duration and response flags. The container checks `/health/live` through Envoy.

## Deployment and verification

Mount routes, public keys, CA certificate and client credentials read-only. Keep issuer signing keys outside the container. Restart after configuration or key changes. Remote key refresh and managed certificate rotation remain future work.

The [isolated suite](../tests/run.py) checks one image against Go and Python APIs, including wrong audiences, forged headers, certificate mismatches, outages and production routes. See [test results](../test.md) and [rollout and rollback](../README.md#release-and-rollback).
