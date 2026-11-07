package jellyfin

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestUsersService_GetUsers(t *testing.T) {
	fixture, err := os.ReadFile("testdata/users_success.json")
	if err != nil {
		t.Fatalf("failed to read fixture: %v", err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/Users" {
			t.Errorf("expected path '/Users', got %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(fixture)
	}))
	defer server.Close()

	client := NewClient(server.URL, "token")
	users, resp, err := client.Users.GetUsers(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
	if len(users) != 1 || users[0].Name != "hicham" {
		t.Errorf("unexpected user data: %+v", users)
	}
}

func TestUsersService_GetUser(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/Users/user-123" {
			t.Errorf("expected path '/Users/user-123', got %q", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"Id":"user-123","Name":"hicham"}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "token")
	user, resp, err := client.Users.GetUser(context.Background(), "user-123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}
	if user.ID != "user-123" || user.Name != "hicham" {
		t.Errorf("unexpected user details: %+v", user)
	}
}

func TestUsersService_GetUser_Validation(t *testing.T) {
	client := NewClient("http://localhost:8096", "token")
	if _, _, err := client.Users.GetUser(context.Background(), "   "); err == nil {
		t.Fatal("expected error on empty user id, got nil")
	}
}
