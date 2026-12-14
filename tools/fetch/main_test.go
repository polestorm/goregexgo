package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func manifest(t *testing.T, root, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(root, "testdata"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "testdata", "sources.json"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestFetchAndCheck(t *testing.T) {
	hits := 0
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if r.URL.Path == "/a.txt" {
			w.Write([]byte("hello"))
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()
	root := t.TempDir()
	good := `{"files":[{"path":"dir/a.txt","url":"` + srv.URL + `/a.txt","sha256":"` + sum([]byte("hello")) + `"}]}`
	manifest(t, root, good)
	if err := run(root, true, srv.Client()); err == nil {
		t.Error("-check passed before the file was fetched")
	}
	if err := run(root, false, srv.Client()); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "testdata", "fetched", "dir", "a.txt")); string(b) != "hello" {
		t.Errorf("fetched file: %q", b)
	}
	before := hits
	if err := run(root, false, srv.Client()); err != nil || hits != before {
		t.Errorf("a file with the right sum was fetched again: %v", err)
	}
	if err := run(root, true, srv.Client()); err != nil {
		t.Errorf("-check: %v", err)
	}

	manifest(t, root, strings.Replace(good, sum([]byte("hello")), sum([]byte("other")), 1))
	if err := run(root, false, srv.Client()); err == nil || !strings.Contains(err.Error(), "SHA-256") {
		t.Errorf("a wrong checksum was accepted: %v", err)
	}
	manifest(t, root, strings.Replace(good, srv.URL+"/a.txt", srv.URL+"/missing", 1))
	os.RemoveAll(filepath.Join(root, "testdata", "fetched"))
	if err := run(root, false, srv.Client()); err == nil {
		t.Error("a missing remote file was accepted")
	}
}

func TestManifestIsValidated(t *testing.T) {
	ok := sum(nil)
	for name, src := range map[string]Source{
		"path escapes":  {Path: "../x", URL: "https://example.org/x", SHA256: ok},
		"absolute path": {Path: "/x", URL: "https://example.org/x", SHA256: ok},
		"empty segment": {Path: "a//x", URL: "https://example.org/x", SHA256: ok},
		"backslash":     {Path: `a\x`, URL: "https://example.org/x", SHA256: ok},
		"no path":       {URL: "https://example.org/x", SHA256: ok},
		"plain http":    {Path: "x", URL: "http://example.org/x", SHA256: ok},
		"short sum":     {Path: "x", URL: "https://example.org/x", SHA256: "abcd"},
	} {
		if validate(src) == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if err := validate(Source{Path: "a/b.txt", URL: "https://example.org/x", SHA256: ok}); err != nil {
		t.Error(err)
	}
}
