package jellyfin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetViewsPreservesCollectionType(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/Users/profile-1/Views" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"Items":[{"Id":"library-1","Name":"Series","Type":"CollectionFolder","CollectionType":"tvshows"}]}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-token")
	views, _, err := client.Library.GetViews(context.Background(), "profile-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(views) != 1 || views[0].Type != "CollectionFolder" || views[0].CollectionType != "tvshows" {
		t.Fatalf("unexpected views: %+v", views)
	}
}

func TestGetPlayedItemsUsesSelectedProfileAndPaging(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/Users/profile-1/Items" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		query := r.URL.Query()
		for key, want := range map[string]string{
			"recursive": "true", "includeItemTypes": "Episode,Movie",
			"filters": "IsPlayed", "sortBy": "DatePlayed", "sortOrder": "Descending",
			"startIndex": "100", "limit": "50",
		} {
			if got := query.Get(key); got != want {
				t.Errorf("%s = %q; want %q", key, got, want)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"Items":[{"Id":"episode-1","Type":"Episode","UserData":{"Played":true,"LastPlayedDate":"2026-11-15T12:00:00Z"}}],"TotalRecordCount":101}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-token")
	page, _, err := client.Library.GetPlayedItems(context.Background(), "profile-1", WithStartIndex(100), WithLimit(50))
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 || page.Items[0].UserData == nil || !page.Items[0].UserData.Played {
		t.Fatalf("unexpected played page: %+v", page)
	}
}

func TestGetAncestorsUsesItemAndProfile(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/Items/episode-1/Ancestors" || r.URL.Query().Get("userId") != "profile-1" {
			t.Errorf("unexpected ancestors request %s", r.URL.String())
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"Id":"series-1","Type":"Series"},{"Id":"library-1","Type":"CollectionFolder","Name":"Anime"}]`))
	}))
	defer server.Close()
	client := NewClient(server.URL, "test-token")
	ancestors, _, err := client.Library.GetAncestors(context.Background(), "episode-1", "profile-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(ancestors) != 2 || ancestors[1].ID != "library-1" {
		t.Fatalf("unexpected ancestors: %+v", ancestors)
	}
}
