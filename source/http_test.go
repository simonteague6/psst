package source_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/simonteague6/psst/source"
)

func TestHTTPSourceDownloadsRawListings(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/.github/scripts/listings.json" {
			t.Errorf("path %s", r.URL.Path)
		}
		w.Write([]byte(`[{"id":"synthetic"}]`))
	}))
	defer server.Close()
	body, err := source.HTTP{Client: server.Client(), URL: server.URL + "/.github/scripts/listings.json"}.Fetch(context.Background())
	if err != nil || string(body) != `[{"id":"synthetic"}]` {
		t.Fatalf("body %s, error %v", body, err)
	}
}
func TestHTTPSourceRejectsUnsuccessfulResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { http.Error(w, "not found", http.StatusNotFound) }))
	defer server.Close()
	_, err := source.HTTP{Client: server.Client(), URL: server.URL}.Fetch(context.Background())
	if err == nil || !strings.Contains(err.Error(), "404") {
		t.Fatalf("error %v", err)
	}
}
