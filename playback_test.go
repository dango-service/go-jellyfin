package jellyfin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestPlaybackService_GetSessions(t *testing.T) {
	fixture, err := os.ReadFile("testdata/sessions_success.json")
	if err != nil {
		t.Fatalf("failed to read fixture: %v", err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/Sessions" {
			t.Errorf("expected path '/Sessions', got %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer server.Close()

	client := NewClient(server.URL, "token")
	sessions, resp, err := client.Playback.GetSessions(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
	if len(sessions) != 1 {
		t.Fatalf("expected 1 session, got %d", len(sessions))
	}
	sess := sessions[0]
	if sess.UserName != "hicham" || sess.NowPlayingItem == nil || sess.NowPlayingItem.Name != "The Journey's End" {
		t.Errorf("unexpected session data: %+v", sess)
	}
	if sess.PositionSeconds() != 300.0 {
		t.Errorf("expected position 300.0 seconds, got %f", sess.PositionSeconds())
	}
	if !sess.IsPlaying() {
		t.Errorf("expected IsPlaying() to be true")
	}
}

func TestPlaybackService_MarkPlayed(t *testing.T) {
	fixture, err := os.ReadFile("testdata/played_mutation_success.json")
	if err != nil {
		t.Fatalf("failed to read fixture: %v", err)
	}

	playedTime := time.Date(2026, 11, 7, 12, 0, 0, 0, time.UTC)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected method POST, got %s", r.Method)
		}
		if r.URL.Path != "/Users/user-1/PlayedItems/ep-1" {
			t.Errorf("expected path '/Users/user-1/PlayedItems/ep-1', got %q", r.URL.Path)
		}
		if r.URL.Query().Get("datePlayed") != "2026-11-07T12:00:00Z" {
			t.Errorf("expected datePlayed query parameter, got %q", r.URL.Query().Get("datePlayed"))
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer server.Close()

	client := NewClient(server.URL, "token")
	data, resp, err := client.Playback.MarkPlayed(context.Background(), "user-1", "ep-1", &playedTime)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
	if !data.Played || data.PlayCount != 1 {
		t.Errorf("unexpected user item data: %+v", data)
	}
}

func TestPlaybackService_MarkPlayed_Validation(t *testing.T) {
	client := NewClient("http://localhost:8096", "token")
	if _, _, err := client.Playback.MarkPlayed(context.Background(), "", "ep-1", nil); err == nil {
		t.Fatal("expected error on empty user id, got nil")
	}
	if _, _, err := client.Playback.MarkPlayed(context.Background(), "user-1", "", nil); err == nil {
		t.Fatal("expected error on empty item id, got nil")
	}
}

func TestPlaybackService_MarkUnplayed(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("expected method DELETE, got %s", r.Method)
		}
		if r.URL.Path != "/Users/user-1/PlayedItems/ep-1" {
			t.Errorf("expected path '/Users/user-1/PlayedItems/ep-1', got %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"Played":false,"PlayCount":0}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "token")
	data, resp, err := client.Playback.MarkUnplayed(context.Background(), "user-1", "ep-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
	if data.Played {
		t.Errorf("expected Played to be false")
	}
}

func TestPlaybackService_MarkUnplayed_Validation(t *testing.T) {
	client := NewClient("http://localhost:8096", "token")
	if _, _, err := client.Playback.MarkUnplayed(context.Background(), "", "ep-1"); err == nil {
		t.Fatal("expected error on empty user id, got nil")
	}
	if _, _, err := client.Playback.MarkUnplayed(context.Background(), "user-1", ""); err == nil {
		t.Fatal("expected error on empty item id, got nil")
	}
}
