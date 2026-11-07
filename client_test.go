package jellyfin

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestNewClient_Defaults(t *testing.T) {
	c := NewClient("http://localhost:8096/", "test-token")

	if c.baseURL != "http://localhost:8096" {
		t.Errorf("expected trimmed baseURL, got %q", c.baseURL)
	}
	if c.token != "test-token" {
		t.Errorf("expected token 'test-token', got %q", c.token)
	}
	if c.clientName != DefaultClientName {
		t.Errorf("expected clientName %q, got %q", DefaultClientName, c.clientName)
	}
	if c.maxBodyBytes != DefaultMaxBodyBytes {
		t.Errorf("expected maxBodyBytes %d, got %d", DefaultMaxBodyBytes, c.maxBodyBytes)
	}
	if c.Users == nil || c.Library == nil || c.Playback == nil {
		t.Fatal("expected sub-services to be initialized")
	}

	auth := c.MediaBrowserAuthHeader()
	if !strings.Contains(auth, `Client="go-jellyfin"`) || !strings.Contains(auth, `Token="test-token"`) {
		t.Errorf("unexpected MediaBrowser auth header: %s", auth)
	}
}

func TestNewClient_Options(t *testing.T) {
	customHTTP := &http.Client{Timeout: 5 * time.Second}
	c := NewClient("http://192.168.1.100:8096", "user-token",
		WithClientInfo("my-app", "living-room", "device-xyz", "2.0.0"),
		WithMaxBodyBytes(4*1024*1024),
		WithHTTPClient(customHTTP),
	)

	if c.clientName != "my-app" || c.deviceName != "living-room" || c.deviceID != "device-xyz" || c.version != "2.0.0" {
		t.Errorf("unexpected client info: %s / %s / %s / %s", c.clientName, c.deviceName, c.deviceID, c.version)
	}
	if c.maxBodyBytes != 4*1024*1024 {
		t.Errorf("expected 4MB maxBodyBytes, got %d", c.maxBodyBytes)
	}
	if c.httpClient != customHTTP {
		t.Fatal("expected custom http client to be set")
	}
}
