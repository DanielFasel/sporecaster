package server

// feature: inspect-project — the page and the two JSON endpoints it reads.

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/DanielFasel/sporecaster/internal/spore"
)

func get(t *testing.T, srv *httptest.Server, path string) (int, string) {
	t.Helper()
	resp, err := http.Get(srv.URL + path)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, string(body)
}

func TestServesTheSporeTheResultsAndThePage(t *testing.T) {
	s := &spore.Spore{App: "calc", Packages: []spore.Package{{Name: "parse"}}}
	results := []spore.Result{{Zoom: 1, Label: "parse — directory present", PackageName: "parse", OK: true}}
	srv := httptest.NewServer(Handler(s, results))
	defer srv.Close()

	code, body := get(t, srv, "/api/spore")
	var gotSpore spore.Spore
	if err := json.Unmarshal([]byte(body), &gotSpore); code != http.StatusOK || err != nil || gotSpore.App != "calc" {
		t.Errorf("/api/spore: %d %v %q", code, err, body)
	}

	code, body = get(t, srv, "/api/verify")
	var gotResults []spore.Result
	if err := json.Unmarshal([]byte(body), &gotResults); code != http.StatusOK || err != nil || len(gotResults) != 1 {
		t.Errorf("/api/verify: %d %v %q", code, err, body)
	}

	if code, body = get(t, srv, "/"); code != http.StatusOK || !strings.Contains(body, "<html") {
		t.Errorf("/: %d, no page", code)
	}
}

func TestNoResultsIsAnEmptyList(t *testing.T) {
	srv := httptest.NewServer(Handler(&spore.Spore{App: "calc"}, nil))
	defer srv.Close()
	if _, body := get(t, srv, "/api/verify"); strings.TrimSpace(body) != "[]" {
		t.Errorf("want [], got %q", body)
	}
}

// Requests are served concurrently, so a handler must not write to state
// they share. The handler is called directly: requests over a real socket
// synchronise through the network and would hide the race from -race.
func TestConcurrentRequests(t *testing.T) {
	h := Handler(&spore.Spore{App: "calc"}, nil)
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/verify", nil))
			if strings.TrimSpace(rec.Body.String()) != "[]" {
				t.Errorf("want [], got %q", rec.Body.String())
			}
		}()
	}
	wg.Wait()
}
