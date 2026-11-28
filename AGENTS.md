# Secure Identity Gateway — Repository Instructions

## Purpose

This repository implements a security-focused identity-aware reverse proxy in Go. It is a learning project intended to demonstrate production-oriented backend, infrastructure, and identity/security engineering.

## Engineering principles

- Write idiomatic, maintainable Go and prefer explicit, simple designs.
- Separate authentication, authorization, proxying, configuration, logging, and infrastructure concerns.
- Use established security libraries; never implement cryptographic primitives manually.
- Never hardcode or log credentials, tokens, cookies, private keys, or secrets.
- Use secure defaults, validate security-sensitive input, and fail closed where appropriate.
- Use `context.Context` for cancellation/timeouts and protect shared mutable state against data races.
- Add focused tests with both success and failure cases. Run `gofmt`, `go vet`, and relevant race tests after changes.

## Security requirements

The eventual implementation must consider JWT algorithm/signature/issuer/audience/time validation, JWKS refresh and rotation, TLS, secure cookies, CSRF, redirect URI validation, authentication/authorization failures, header sanitization, proxy trust boundaries, SSRF, secret exposure, and concurrent cache access.

Do not claim a feature is secure without documenting its properties and limitations. Keep `README.md` current with architecture, setup, testing, security model, limitations, and roadmap.

## Development workflow

Before each milestone, inspect the repository and state a focused plan. Limit changes to that milestone, update tests and documentation, and report commands/results plus unresolved limitations. Avoid large dependencies without explaining why.
