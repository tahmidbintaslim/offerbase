---
name: go-backend
description: Use when implementing or changing Go API endpoints, services, or backend modules.
---
# Go backend workflow
1. Confirm the endpoint exists in the OpenAPI spec; if not, update the spec first (api contract change).
2. Write a failing test (table-driven unit test for the service; handler test for HTTP behavior incl. 401/403/404).
3. Implement: handler (decode/authorize/call/encode) → service (logic) → store (SQL, owner-scoped).
4. Run `gofmt`, `go vet ./...`, `go test ./...`. Paste real output.
5. Check: every query owner-scoped? errors wrapped? no candidate data in logs?
