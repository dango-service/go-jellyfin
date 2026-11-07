# Jellyfin REST API and Webhook Technical Reference

Technical specification for Jellyfin Media Server REST API (`https://api.jellyfin.org`) and Jellyfin Webhook Plugin.

---

## 1. Authentication & Headers

- Modern authorization header:
  `Authorization: MediaBrowser Client="go-jellyfin", Device="dango", DeviceId="...", Version="0.1.0", Token="<token>"`
- Legacy authorization header: `X-Emby-Token: <token>`.
- Content negotiation: `Accept: application/json`.

---

## 2. Key Endpoints Overview

- `GET /Users`: List all server users.
- `GET /Users/{userId}`: User details and permissions.
- `GET /Users/{userId}/Views`: Library views (e.g. "Anime", "TV Shows", "Movies").
- `GET /Users/{userId}/Items`: Query items in user library with filters (`includeItemTypes`, `parentId`, `filters`, `recursive`).
- `GET /Users/{userId}/Items/{itemId}`: Detailed metadata item with `UserData`.
- `GET /Shows/{seriesId}/Episodes`: Query episodes belonging to a series.
- `GET /Sessions`: Active playback sessions across all users.
- `POST /Users/{userId}/PlayedItems/{itemId}`: Mark item as played.
- `DELETE /Users/{userId}/PlayedItems/{itemId}`: Unmark item as played.

---

## 3. Webhook Format (`jellyfin-plugin-webhook`)

- Notification types: `PlaybackStart`, `PlaybackProgress`, `PlaybackStop`, `UserCreated`, `ItemAdded`.
- Delivers JSON body with `NotificationType`, `ItemType`, `ItemId`, `Name`, `SeriesName`, `SeasonNumber00`, `EpisodeNumber00`, `PlayedToCompletion`, `RunTime`, `PlaybackPosition`.
