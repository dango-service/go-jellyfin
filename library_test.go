package jellyfin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestLibraryService_GetViews(t *testing.T) {
	fixture, err := os.ReadFile("testdata/views_success.json")
	if err != nil {
		t.Fatalf("failed to read fixture: %v", err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/Users/user-1/Views" {
			t.Errorf("expected path '/Users/user-1/Views', got %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer server.Close()

	client := NewClient(server.URL, "token")
	views, resp, err := client.Library.GetViews(context.Background(), "user-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
	if len(views) != 2 || views[0].Name != "Anime" {
		t.Errorf("unexpected views: %+v", views)
	}
}

func TestLibraryService_GetViews_Validation(t *testing.T) {
	client := NewClient("http://localhost:8096", "token")
	if _, _, err := client.Library.GetViews(context.Background(), ""); err == nil {
		t.Fatal("expected error on empty user id, got nil")
	}
}

func TestLibraryService_GetItems(t *testing.T) {
	fixture, err := os.ReadFile("testdata/items_success.json")
	if err != nil {
		t.Fatalf("failed to read fixture: %v", err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/Users/user-1/Items" {
			t.Errorf("expected path '/Users/user-1/Items', got %q", r.URL.Path)
		}
		if r.URL.Query().Get("parentId") != "view-anime-id" {
			t.Errorf("expected parentId 'view-anime-id', got %q", r.URL.Query().Get("parentId"))
		}
		if r.URL.Query().Get("includeItemTypes") != "Series" {
			t.Errorf("expected includeItemTypes 'Series', got %q", r.URL.Query().Get("includeItemTypes"))
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer server.Close()

	client := NewClient(server.URL, "token")
	res, resp, err := client.Library.GetItems(context.Background(), "user-1",
		WithParentID("view-anime-id"),
		WithIncludeItemTypes("Series"),
		WithRecursive(true),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
	if len(res.Items) != 1 || res.Items[0].Name != "Sousou no Frieren" {
		t.Errorf("unexpected items: %+v", res.Items)
	}
	if res.Items[0].ProviderIds.AniList() != "154587" || res.Items[0].ProviderIds.MAL() != "52991" {
		t.Errorf("unexpected provider ids: %+v", res.Items[0].ProviderIds)
	}
}

func TestLibraryService_GetItems_Validation(t *testing.T) {
	client := NewClient("http://localhost:8096", "token")
	if _, _, err := client.Library.GetItems(context.Background(), "   "); err == nil {
		t.Fatal("expected error on empty user id, got nil")
	}
}

func TestLibraryService_GetItem(t *testing.T) {
	fixture, err := os.ReadFile("testdata/item_details_success.json")
	if err != nil {
		t.Fatalf("failed to read fixture: %v", err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/Users/user-1/Items/ep-frieren-1" {
			t.Errorf("expected path '/Users/user-1/Items/ep-frieren-1', got %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer server.Close()

	client := NewClient(server.URL, "token")
	item, resp, err := client.Library.GetItem(context.Background(), "user-1", "ep-frieren-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
	if item.Name != "The Journey's End" || item.IndexNumber != 1 {
		t.Errorf("unexpected item: %+v", item)
	}
	if !item.IsPlayed() || item.UserData.PlayCount != 1 {
		t.Errorf("expected item played with count 1, got %+v", item.UserData)
	}
}

func TestLibraryService_GetItem_Validation(t *testing.T) {
	client := NewClient("http://localhost:8096", "token")
	if _, _, err := client.Library.GetItem(context.Background(), "", "item"); err == nil {
		t.Fatal("expected error on empty user id, got nil")
	}
	if _, _, err := client.Library.GetItem(context.Background(), "user", ""); err == nil {
		t.Fatal("expected error on empty item id, got nil")
	}
}

func TestLibraryService_GetEpisodes(t *testing.T) {
	fixture, err := os.ReadFile("testdata/episodes_success.json")
	if err != nil {
		t.Fatalf("failed to read fixture: %v", err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/Shows/series-1/Episodes" {
			t.Errorf("expected path '/Shows/series-1/Episodes', got %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer server.Close()

	client := NewClient(server.URL, "token")
	episodes, resp, err := client.Library.GetEpisodes(context.Background(), "series-1", "user-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
	if len(episodes) != 2 {
		t.Fatalf("expected 2 episodes, got %d", len(episodes))
	}
	if episodes[0].IndexNumber != 1 || episodes[1].IndexNumber != 2 {
		t.Errorf("unexpected episode numbers: %+v", episodes)
	}
}

func TestLibraryService_GetEpisodes_Validation(t *testing.T) {
	client := NewClient("http://localhost:8096", "token")
	if _, _, err := client.Library.GetEpisodes(context.Background(), "   ", "user-1"); err == nil {
		t.Fatal("expected error on empty series id, got nil")
	}
}
