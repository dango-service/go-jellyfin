package jellyfin

import (
	"encoding/json"
	"testing"
)

func TestProviderIds_Extractors(t *testing.T) {
	p := ProviderIds{
		"AniList": "154587",
		"Mal":     "52991",
		"AniDB":   "17617",
		"Tvdb":    "404080",
		"Tmdb":    "209867",
		"Imdb":    "tt22064048",
	}

	if p.AniList() != "154587" {
		t.Errorf("expected AniList 154587, got %q", p.AniList())
	}
	if p.MAL() != "52991" {
		t.Errorf("expected MAL 52991, got %q", p.MAL())
	}
	if p.AniDB() != "17617" {
		t.Errorf("expected AniDB 17617, got %q", p.AniDB())
	}
	if p.TVDB() != "404080" {
		t.Errorf("expected TVDB 404080, got %q", p.TVDB())
	}
	if p.TMDB() != "209867" {
		t.Errorf("expected TMDB 209867, got %q", p.TMDB())
	}
	if p.IMDb() != "tt22064048" {
		t.Errorf("expected IMDb tt22064048, got %q", p.IMDb())
	}
	if p.Get("nonexistent") != "" {
		t.Errorf("expected empty string for missing provider")
	}
}

func TestBaseItemDto_DurationAndPlayed(t *testing.T) {
	item := BaseItemDto{
		ID:           "item-1",
		Name:         "The Journey's End",
		RunTimeTicks: 14750000000, // 1475 seconds (10,000,000 ticks = 1 sec)
		UserData: &UserItemDataDto{
			Played:    true,
			PlayCount: 2,
		},
	}

	if item.DurationSeconds() != 1475.0 {
		t.Errorf("expected 1475.0 seconds, got %f", item.DurationSeconds())
	}
	if !item.IsPlayed() {
		t.Errorf("expected IsPlayed() to be true")
	}

	unplayedItem := BaseItemDto{
		ID: "item-2",
	}
	if unplayedItem.IsPlayed() {
		t.Errorf("expected IsPlayed() to be false when UserData is nil")
	}
	if unplayedItem.DurationSeconds() != 0 {
		t.Errorf("expected 0 seconds when RunTimeTicks <= 0")
	}
}

func TestQueryResult_Unmarshal(t *testing.T) {
	jsonBytes := []byte(`{
		"Items": [
			{"Id": "ep-1", "Name": "Episode 1"}
		],
		"TotalRecordCount": 1,
		"StartIndex": 0
	}`)

	var qr QueryResult
	if err := json.Unmarshal(jsonBytes, &qr); err != nil {
		t.Fatalf("unexpected unmarshal error: %v", err)
	}

	if qr.TotalRecordCount != 1 || len(qr.Items) != 1 || qr.Items[0].Name != "Episode 1" {
		t.Errorf("unexpected query result data: %+v", qr)
	}
}
