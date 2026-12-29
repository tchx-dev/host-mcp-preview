# Contributing

Use Go 1.25 and run gofmt, go test ./... and go vet ./... before submitting
changes. Include tests for behavior changes and document public configuration
changes in English. Never include secrets or private deployment details.
Report security issues using SECURITY.md rather than public issues.
Contributions are licensed under Apache-2.0.

## Repository layout

- cmd and internal: Go application and colocated unit tests.
- Root Dockerfile and compose.yaml: local development.
- deploy/docker and deploy/native: published distribution inputs.
- scripts: build, packaging and release validation helpers.
- tests: end-to-end and deployment tests, fixtures and shared test helpers.
- docs: user and maintainer documentation.
- dist: generated artifacts (not tracked).
