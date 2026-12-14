// Command fetch downloads the files listed in testdata/sources.json into testdata/fetched and checks their
// SHA-256 sums. The files are test material and source data by other authors; they are not committed.
//
// Usage, from the repository root:
//
//	go -C tools/fetch run . -root ../..
//
// A file that is already present with the right sum is not downloaded again. With -check nothing is
// downloaded: the command only reports whether every file is present and intact.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Source is one file of the manifest.
type Source struct {
	Path   string `json:"path"`   // below testdata/fetched, with forward slashes
	URL    string `json:"url"`    // pinned: a commit or a dated version, never a moving branch
	SHA256 string `json:"sha256"` // of the file
	Note   string `json:"note"`
}

// Manifest is testdata/sources.json.
type Manifest struct {
	Note  string   `json:"note"`
	Files []Source `json:"files"`
}

func main() {
	root := flag.String("root", ".", "repository root")
	check := flag.Bool("check", false, "only verify the files that are present")
	flag.Parse()
	if err := run(*root, *check, http.DefaultClient); err != nil {
		fmt.Fprintln(os.Stderr, "fetch:", err)
		os.Exit(1)
	}
}

func run(root string, check bool, client *http.Client) error {
	data, err := os.ReadFile(filepath.Join(root, "testdata", "sources.json"))
	if err != nil {
		return err
	}
	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return fmt.Errorf("testdata/sources.json: %w", err)
	}
	for _, src := range m.Files {
		if err := validate(src); err != nil {
			return err
		}
		dest := filepath.Join(root, "testdata", "fetched", filepath.FromSlash(src.Path))
		if have, err := os.ReadFile(dest); err == nil && sum(have) == src.SHA256 {
			fmt.Println("ok      ", src.Path)
			continue
		}
		if check {
			return fmt.Errorf("%s is missing or does not have the recorded checksum", src.Path)
		}
		body, err := download(client, src.URL)
		if err != nil {
			return fmt.Errorf("%s: %w", src.Path, err)
		}
		if got := sum(body); got != src.SHA256 {
			return fmt.Errorf("%s: the downloaded file has SHA-256 %s, the manifest records %s", src.Path, got, src.SHA256)
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dest, body, 0o644); err != nil {
			return err
		}
		fmt.Println("fetched ", src.Path)
	}
	return nil
}

// validate refuses a manifest entry that could write outside testdata/fetched or that is not pinned by a sum.
func validate(src Source) error {
	if src.Path == "" || strings.HasPrefix(src.Path, "/") || strings.Contains(src.Path, "\\") {
		return fmt.Errorf("manifest: bad path %q", src.Path)
	}
	for _, part := range strings.Split(src.Path, "/") {
		if part == "" || part == "." || part == ".." {
			return fmt.Errorf("manifest: bad path %q", src.Path)
		}
	}
	if !strings.HasPrefix(src.URL, "https://") {
		return fmt.Errorf("manifest: %s: the address must use https", src.Path)
	}
	if b, err := hex.DecodeString(src.SHA256); err != nil || len(b) != sha256.Size {
		return fmt.Errorf("manifest: %s: bad SHA-256", src.Path)
	}
	return nil
}

// maxSize bounds one downloaded file.
const maxSize = 64 << 20

func download(client *http.Client, url string) ([]byte, error) {
	c := *client
	c.Timeout = 2 * time.Minute
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "goregexgo-fetch")
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", url, resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxSize+1))
	if err != nil {
		return nil, err
	}
	if len(body) > maxSize {
		return nil, fmt.Errorf("%s: larger than %d bytes", url, maxSize)
	}
	return body, nil
}

func sum(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}
