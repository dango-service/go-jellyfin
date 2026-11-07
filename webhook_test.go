package jellyfin

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestParseWebhook_Success(t *testing.T) {
	fixture, err := os.ReadFile("testdata/webhook_playback_stop.json")
	if err != nil {
		t.Fatalf("failed to read fixture: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/webhook", bytes.NewReader(fixture))
	req.Header.Set("Content-Type", "application/json")

	payload, err := ParseWebhook(req)
	if err != nil {
		t.Fatalf("unexpected error parsing webhook: %v", err)
	}

	if !payload.IsPlaybackStop() {
		t.Errorf("expected IsPlaybackStop() true")
	}
	if payload.IsPlaybackStart() || payload.IsPlaybackProgress() {
		t.Errorf("expected other predicates false")
	}
	if payload.Username != "hicham" || payload.SeriesName != "Sousou no Frieren" {
		t.Errorf("unexpected payload content: %+v", payload)
	}
	if payload.Season() != 1 || payload.Episode() != 1 {
		t.Errorf("expected season 1, episode 1, got %d / %d", payload.Season(), payload.Episode())
	}
	if !payload.IsCompleted() {
		t.Errorf("expected IsCompleted() to be true")
	}
	if payload.ProviderIds.AniList() != "154587" || payload.ProviderIds.MAL() != "52991" {
		t.Errorf("unexpected provider ids: %+v", payload.ProviderIds)
	}
}

func TestParseWebhook_Validation(t *testing.T) {
	// 1. Nil request
	if _, err := ParseWebhook(nil); err == nil {
		t.Fatal("expected error on nil request, got nil")
	}

	// 2. GET request
	getReq := httptest.NewRequest(http.MethodGet, "/webhook", nil)
	if _, err := ParseWebhook(getReq); err == nil {
		t.Fatal("expected error on GET request, got nil")
	}

	// 3. Missing NotificationType
	badJSON := httptest.NewRequest(http.MethodPost, "/webhook", bytes.NewBufferString(`{"Name":"Test"}`))
	if _, err := ParseWebhook(badJSON); err == nil {
		t.Fatal("expected error on missing NotificationType, got nil")
	}
}

func TestWebhookPayload_PredicatesAndHelpers(t *testing.T) {
	start := WebhookPayload{NotificationType: NotificationPlaybackStart}
	progress := WebhookPayload{NotificationType: NotificationPlaybackProgress}
	stop := WebhookPayload{NotificationType: NotificationPlaybackStop}

	if !start.IsPlaybackStart() {
		t.Error("expected IsPlaybackStart true")
	}
	if !progress.IsPlaybackProgress() {
		t.Error("expected IsPlaybackProgress true")
	}
	if !stop.IsPlaybackStop() {
		t.Error("expected IsPlaybackStop true")
	}

	// Parsing strings when ints are 0
	formatted := WebhookPayload{
		SeasonNumber00:  "03",
		EpisodeNumber00: "12",
	}
	if formatted.Season() != 3 || formatted.Episode() != 12 {
		t.Errorf("expected season 3 and episode 12, got %d / %d", formatted.Season(), formatted.Episode())
	}

	// Progress ratio calculation
	ratioCompleted := WebhookPayload{
		RunTimeTicks:          1000,
		PlaybackPositionTicks: 950,
	}
	if !ratioCompleted.IsCompleted() {
		t.Error("expected 95% progress to be completed")
	}

	ratioIncomplete := WebhookPayload{
		RunTimeTicks:          1000,
		PlaybackPositionTicks: 500,
	}
	if ratioIncomplete.IsCompleted() {
		t.Error("expected 50% progress to be incomplete")
	}
}
