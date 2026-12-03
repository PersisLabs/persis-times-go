// Command fetch-fixtures mengunduh fixture paritas dari PersisLabs/persis-times-fixtures (versi + sha256 dipin di
// testdata/fixtures.lock.json) ke testdata/fixtures/.
//
//	go run ./scripts/fetch-fixtures
package main

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

type lock struct {
	Repo    string `json:"repo"`
	Version string `json:"version"`
	Asset   string `json:"asset"`
	SHA256  string `json:"sha256"`
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "fetch-fixtures:", err)
		os.Exit(1)
	}
}

func run() error {
	raw, err := os.ReadFile(filepath.Join("testdata", "fixtures.lock.json"))
	if err != nil {
		return err
	}
	var l lock
	if err := json.Unmarshal(raw, &l); err != nil {
		return err
	}
	out := filepath.Join("testdata", "fixtures")
	marker := filepath.Join(out, ".lock")
	want := l.Version + " " + l.SHA256
	if b, err := os.ReadFile(marker); err == nil && string(b) == want {
		fmt.Printf("Fixture %s sudah terpasang di %s.\n", l.Version, out)
		return nil
	}

	url := fmt.Sprintf("https://github.com/%s/releases/download/%s/%s", l.Repo, l.Version, l.Asset)
	fmt.Println("Mengunduh", url)
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %s", resp.Status)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(body)
	if got := hex.EncodeToString(sum[:]); got != l.SHA256 {
		return fmt.Errorf("sha256 fixture tidak cocok: %s (diharapkan %s)", got, l.SHA256)
	}

	if err := os.RemoveAll(out); err != nil {
		return err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	gz, err := gzip.NewReader(strings.NewReader(string(body)))
	if err != nil {
		return err
	}
	tr := tar.NewReader(gz)
	n := 0
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if h.Typeflag != tar.TypeReg || path.Ext(h.Name) != ".json" {
			continue
		}
		dst := filepath.Join(out, path.Base(h.Name)) // diratakan; nama dasar saja (tanpa path traversal)
		f, err := os.Create(dst)
		if err != nil {
			return err
		}
		if _, err := io.Copy(f, io.LimitReader(tr, 512<<20)); err != nil {
			f.Close()
			return err
		}
		if err := f.Close(); err != nil {
			return err
		}
		n++
	}
	if err := os.WriteFile(marker, []byte(want), 0o644); err != nil {
		return err
	}
	fmt.Printf("Fixture %s → %s (%d file)\n", l.Version, out, n)
	return nil
}
