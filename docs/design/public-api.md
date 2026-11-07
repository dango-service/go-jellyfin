# Public API Contract  -  go-jellyfin

Public interface contract and signatures for `go-jellyfin`.

---

## 1. Client Constructor & Options

```go
type Client struct {
    Users    *UsersService
    Library  *LibraryService
    Playback *PlaybackService
}

func NewClient(baseURL, token string, opts ...ClientOption) *Client

type ClientOption func(*Client)

func WithHTTPClient(httpClient *http.Client) ClientOption
func WithClientInfo(client, device, deviceID, version string) ClientOption
func WithMaxBodyBytes(maxBytes int64) ClientOption
```

---

## 2. Service Signatures

### UsersService
```go
func (s *UsersService) GetUsers(ctx context.Context) ([]UserDto, *Response, error)
func (s *UsersService) GetUser(ctx context.Context, userID string) (*UserDto, *Response, error)
```

### LibraryService
```go
func (s *LibraryService) GetViews(ctx context.Context, userID string) ([]BaseItemDto, *Response, error)
func (s *LibraryService) GetItems(ctx context.Context, userID string, opts ...QueryOption) (*QueryResult, *Response, error)
func (s *LibraryService) GetItem(ctx context.Context, userID, itemID string) (*BaseItemDto, *Response, error)
func (s *LibraryService) GetEpisodes(ctx context.Context, seriesID, userID string, opts ...QueryOption) ([]BaseItemDto, *Response, error)
```

### PlaybackService
```go
func (s *PlaybackService) GetSessions(ctx context.Context) ([]SessionInfoDto, *Response, error)
func (s *PlaybackService) MarkPlayed(ctx context.Context, userID, itemID string, datePlayed *time.Time) (*UserItemDataDto, *Response, error)
func (s *PlaybackService) MarkUnplayed(ctx context.Context, userID, itemID string) (*UserItemDataDto, *Response, error)
```

### Webhook Parser
```go
func ParseWebhook(r *http.Request) (*WebhookPayload, error)
```
