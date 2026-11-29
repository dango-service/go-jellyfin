package jellyfin

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLibraryResponseRequiresResultObject(t *testing.T) {
	for _, body := range []string{"", "  ", "null", `{"Items":{}}`, `{"Items":`} {
		t.Run(body, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, body) }))
			defer srv.Close()
			c := NewClient(srv.URL, "fixture", WithHTTPClient(srv.Client()))
			if _, _, err := c.Library.GetItems(context.Background(), "user"); err == nil {
				t.Fatal("invalid item page accepted")
			}
		})
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			w.WriteHeader(204)
			return
		}
		fmt.Fprint(w, `{"Items":[],"TotalRecordCount":0}`)
	}))
	defer srv.Close()
	c := NewClient(srv.URL, "fixture", WithHTTPClient(srv.Client()))
	if row, _, err := c.Library.GetItems(context.Background(), "user"); err != nil || len(row.Items) != 0 {
		t.Fatalf("valid empty page rejected: %+v %v", row, err)
	}
	if _, err := c.doRequest(context.Background(), http.MethodDelete, "/fixture", nil, "", nil); err != nil {
		t.Fatal(err)
	}
}

func TestLibraryResponseAllowsNullableOrOmittedItems(t *testing.T) {
	for _, body := range []string{`{"Items":null,"TotalRecordCount":0}`, `{"TotalRecordCount":0}`, `{}`} {
		t.Run(body, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, body) }))
			defer srv.Close()
			c := NewClient(srv.URL, "fixture", WithHTTPClient(srv.Client()))
			if row, _, err := c.Library.GetItems(context.Background(), "user"); err != nil || len(row.Items) != 0 {
				t.Fatalf("valid nullable page rejected: %+v %v", row, err)
			}
		})
	}
}
