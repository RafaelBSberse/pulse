package webui

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func serve(t *testing.T, path string) *httptest.ResponseRecorder {
	h := FS(fstest.MapFS{
		"index.html":      {Data: []byte("<html>shell</html>")},
		"sw.js":           {Data: []byte("//sw")},
		"assets/app-1.js": {Data: []byte("//app")},
	})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
	return rec
}

func TestSPAFallbackAndCaching(t *testing.T) {
	if r := serve(t, "/session/today"); r.Code != 200 || r.Body.String() != "<html>shell</html>" {
		t.Fatalf("client route: %d %q", r.Code, r.Body)
	}
	if r := serve(t, "/"); r.Code != 200 {
		t.Fatalf("root: %d", r.Code)
	}
	if r := serve(t, "/assets/app-1.js"); r.Header().Get("Cache-Control") != "public, max-age=31536000, immutable" {
		t.Fatalf("asset cache: %q", r.Header().Get("Cache-Control"))
	}
	if r := serve(t, "/sw.js"); r.Header().Get("Cache-Control") != "no-cache" {
		t.Fatal("service worker must always revalidate")
	}
	if r := serve(t, "/assets/missing.js"); r.Code != http.StatusNotFound {
		t.Fatalf("missing asset must 404, got %d", r.Code)
	}
}

func TestMissingBuildGivesAHelpfulError(t *testing.T) {
	rec := httptest.NewRecorder()
	FS(fstest.MapFS{}).ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("want 503, got %d", rec.Code)
	}
}
