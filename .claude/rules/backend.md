---
paths:
  - "**/*.go"
---
# Go backend rules
- `gofmt` + `go vet` clean. Errors wrapped with context (`fmt.Errorf("load job %s: %w", id, err)`).
- `context.Context` is the first parameter on anything doing I/O.
- Handlers stay thin: decode → authorize → call service → encode. Business logic lives in services.
- Every query that touches candidate data filters by the authenticated owner ID.
- Table-driven tests next to the code. Integration tests hit a real Postgres (testcontainers or compose).
- No global mutable state. Config from env, validated at startup.
