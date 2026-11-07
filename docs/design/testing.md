# Testing Strategy  -  go-jellyfin

Deterministic testing strategy for `go-jellyfin`.

---

## 1. Zero Network Policy

- All unit tests must communicate exclusively with `net/http/httptest.Server`.
- Real network calls to live Jellyfin instances are strictly prohibited during tests.

---

## 2. Table-Driven Tests & Fixtures

- Tests must use `t.Run` for table-driven scenarios covering:
  - Success responses with realistic JSON fixtures in `testdata/`.
  - HTTP 401 Unauthorized, HTTP 404 Not Found, and HTTP 400 Bad Request.
  - Context cancellation and timeout handling.
  - Webhook payloads (Start, Progress, Stop).
  - Empty or invalid input arguments.

---

## 3. Test Coverage Goals

- Core transport, authentication headers, and webhook parser: 100% coverage.
- All service endpoints: covered by positive and negative tests.
