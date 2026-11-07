# Scope and Bounded Context  -  go-jellyfin

Scope of supported features and boundaries for `go-jellyfin`.

---

## 1. Supported Features

- Querying users and user permissions.
- Querying user library views (Anime, Shows, Movies).
- Querying series, seasons, and episodes with `UserData` and native `ProviderIds`.
- Helper methods for `AniList()`, `MAL()`, `AniDB()`, `TVDB()`, `TMDB()`, and `IMDb()`.
- Active streaming sessions inspection (`/Sessions`).
- Watched state mutations (`MarkPlayed`, `MarkUnplayed`).
- Webhook JSON parsing for `jellyfin-plugin-webhook`.

---

## 2. Excluded Features

- Local SQLite tracking database operations (responsibility of Dango).
- Tracker mutations (AniList, Kitsu, Trakt, Simkl, MyAnimeList).
- Direct media file streaming or transcode management.
