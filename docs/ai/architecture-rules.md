# Architecture Rules  -  go-jellyfin

Architectural invariants for `go-jellyfin`. Every contribution must uphold these constraints.

---

## 1. Zero External Dependencies

- `go-jellyfin` must depend ONLY on the Go standard library.
- No third-party Jellyfin SDKs, OpenAPI generators, or HTTP routers.
- Standard packages only: `net/http`, `encoding/json`, `context`, `time`, `net/url`, `fmt`, `errors`, `io`.

---

## 2. Stateless Client & Authentication

- The root `Client` holds references to modular domain services (`Users`, `Library`, `Playback`).
- Primary header: `Authorization: MediaBrowser Client="go-jellyfin", Device="dango", DeviceId="...", Version="0.1.0", Token="..."`.
- Fallback header: `X-Emby-Token: <token>`.
- Mandatory header on all outgoing requests: `Accept: application/json`.

---

## 3. Streaming Deserialization & Bounded Memory

- Deserialization MUST use `json.NewDecoder` on `io.LimitReader(resp.Body, maxBodyBytes)`.
- Default body ceiling: 10 MiB (`10 * 1024 * 1024` bytes).
- Never read unbounded streams via `io.ReadAll(resp.Body)`.

---

## 4. Native Provider IDs

- Jellyfin provides native key-value provider mapping: `ProviderIds: { "AniList": "...", "Mal": "...", "Tvdb": "...", "Tmdb": "...", "Imdb": "..." }`.
- Strongly typed helpers must be exposed on items (`AniList()`, `MAL()`, `AniDB()`, `TVDB()`, `TMDB()`, `IMDb()`).

---

## 5. Security & Credential Protection

- `Client` credentials and tokens must never be logged in raw form.
- Pass tokens via HTTP headers rather than URL query parameters to avoid proxy log leakage.
- Sensitive structures must implement string masking (`[REDACTED]`).
