package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLoadDotenvAndProcessOverrides(t *testing.T) {
	root := t.TempDir()
	writeEnv(t, root, "SEARCH_HTTP_ADDR=127.0.0.1:8180\n"+
		"SEARCH_WEB_DIR=frontend/custom\n"+
		"SEARCH_IMPORT_SOURCE=../other-blog\n"+
		"SEARCH_BM25_B=0\n"+
		"SEARCH_BM25_TITLE_BOOST=4.5\n"+
		"SEARCH_EMBEDDING_TIMEOUT=2m30s\n"+
		"SEARCH_RRF_WINDOW=5\n"+
		"SEARCH_RRF_RANK_CONSTANT=20\n")
	process := map[string]string{"SEARCH_HTTP_ADDR": " 127.0.0.1:8280 ", "SEARCH_RRF_WINDOW": "7"}
	cfg, err := load(root, func(name string) (string, bool) {
		value, ok := process[name]
		return value, ok
	})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTP.Addr != "127.0.0.1:8280" || cfg.Search.RRFWindow != 7 || cfg.Search.RRFRankConstant != 20 {
		t.Fatalf("wrong precedence: addr=%s window=%d rank=%d", cfg.HTTP.Addr, cfg.Search.RRFWindow, cfg.Search.RRFRankConstant)
	}
	if cfg.HTTP.WebDir != filepath.Join(root, "frontend/custom") ||
		cfg.Import.Source != filepath.Join(root, "../other-blog") {
		t.Fatalf("relative .env paths were not resolved from project root: %s, %s", cfg.HTTP.WebDir, cfg.Import.Source)
	}
	if cfg.Import.BM25B != 0 || cfg.Search.TitleBoost != 4.5 || cfg.Embedding.Timeout != 150*time.Second ||
		cfg.Embedding.Dimensions != 1024 {
		t.Fatalf("wrong typed settings: import=%+v search=%+v embedding timeout=%s", cfg.Import, cfg.Search, cfg.Embedding.Timeout)
	}
}

func TestLoadWithoutDotenvPreservesDefaultsAndShellPath(t *testing.T) {
	root := t.TempDir()
	cfg, err := load(root, func(name string) (string, bool) {
		if name == "SEARCH_WEB_DIR" {
			return "./dist", true
		}
		return "", false
	})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTP.WebDir != "./dist" || cfg.Import.Source != filepath.Join(root, "../Natsusaka-blog") ||
		cfg.Search.RRFWindow != 8 || cfg.Search.RRFRankConstant != 60 {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
}

func TestLoadRejectsInvalidSetting(t *testing.T) {
	root := t.TempDir()
	writeEnv(t, root, "SEARCH_BM25_B=NaN\n")
	_, err := load(root, func(string) (string, bool) { return "", false })
	if err == nil || !strings.Contains(err.Error(), "SEARCH_BM25_B") {
		t.Fatalf("wanted an error naming SEARCH_BM25_B, got %v", err)
	}
}

func TestFindProjectFromBackend(t *testing.T) {
	root := t.TempDir()
	backend := filepath.Join(root, "backend")
	start := filepath.Join(backend, "cmd", "api")
	if err := os.MkdirAll(start, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(backend, "go.mod"), []byte("module natsusaka-search\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if found := findProject(start); found != root {
		t.Fatalf("got project %q, want %q", found, root)
	}
}

func writeEnv(t *testing.T, root, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, ".env"), []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}
