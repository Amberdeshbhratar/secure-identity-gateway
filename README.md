# Secure Identity Gateway

A production-style, Go-based identity-aware reverse proxy. The gateway will authenticate users with OpenID Connect (OIDC) and OAuth 2.0, validate JWTs using rotating JWKS keys, authorize requests based on claims/scopes, and safely proxy traffic to configured downstream services.

## Status

**Foundation milestone in progress.** The repository currently contains a configurable HTTP service with structured JSON logs, liveness/readiness endpoints, and graceful shutdown. It does **not** authenticate requests or proxy upstream traffic yet; neither endpoint should be exposed as an identity gateway.

## Project demo

The intended request path is shown below. Later milestones will turn each highlighted stage into a tested implementation.

![Gateway request flow](docs/images/gateway-demo-flow.png)

## Architecture and roadmap

The high-level design places the gateway at the trust boundary. Identity-provider, JWKS, and observability integrations are external dependencies; LDAP/Active Directory is explicitly a later milestone.

![High-level design](docs/images/high-level-design.png)

```text
Client -> Secure Identity Gateway -> protected downstream services
              |       |       |
             OIDC    JWKS    LDAP/AD (later milestones)
```

1. Foundation: configuration, HTTP lifecycle, health checks, logging, tests.
2. Reverse proxy: fixed configured upstreams, timeouts, trusted headers, failure handling.
3. OIDC: authorization-code flow with PKCE, state, nonce, secure sessions.
4. Token security: JWT validation, JWKS cache/rotation, issuer/audience/time checks.
5. Authorization: claims/scopes/roles and protected route policies.
6. TLS/PKI, LDAP/AD, hardening, end-to-end tests, observability, and deployment.

## Threat model (initial)

The gateway will sit at a trust boundary between users and internal services. Primary risks include token forgery or replay, authorization bypass, malicious redirect targets, key-rotation failures, secret leakage, request-header spoofing, SSRF through dynamic upstreams, denial of service, and unsafe concurrent cache access. Future milestones must define a concrete control and tests for each relevant risk.

## Prerequisites

- Go 1.22 or newer

## Run locally

```powershell
$env:SIG_LISTEN_ADDR = ":8080"
go run ./cmd/gateway
```

Then visit `http://localhost:8080/livez` or `http://localhost:8080/readyz`.

## Configuration

| Variable | Default | Meaning |
| --- | --- | --- |
| `SIG_LISTEN_ADDR` | `:8080` | TCP address for the HTTP server |
| `SIG_SHUTDOWN_TIMEOUT` | `10s` | Maximum graceful-shutdown duration |

Invalid timeout values cause startup to fail. Secrets are intentionally not configured in this first milestone.

## Test and quality commands

```powershell
gofmt -w .
go vet ./...
go test ./...
go test -race ./...
```

## Current limitations

There is no OIDC/OAuth implementation, JWT verification, authorization, reverse proxy, TLS listener, persistent session store, LDAP integration, or deployment configuration. The health endpoints only establish process availability; they do not attest to any identity-provider or upstream-service dependency.
