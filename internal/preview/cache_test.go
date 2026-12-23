package preview

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/orochi235/perch/v2/internal/backend/swiftappkit"
)

func TestTheCacheDropsOnlyWhatHasGoneUnused(t *testing.T) {
	s := parse(t, "app: {name: w, id: dev.example.w, icon: circle, interval: 10s}\nmenu:\n  - {text: Quit, quit: true}\n")
	files, err := swiftappkit.New().EmitPreview(s)
	if err != nil {
		t.Fatal(err)
	}
	r := Renderer{CacheDir: t.TempDir()}
	aged := func(name string, age time.Duration) string {
		path := filepath.Join(r.CacheDir, name)
		if err := os.WriteFile(path, nil, 0o755); err != nil {
			t.Fatal(err)
		}
		at := time.Now().Add(-age)
		if err := os.Chtimes(path, at, at); err != nil {
			t.Fatal(err)
		}
		return path
	}
	used := aged(sourceHash(files), 2*keepUnused)
	recent := aged("recent", keepUnused/2)
	unused := aged("unused", 2*keepUnused)

	if got, _, err := r.binary(s); err != nil || got != used {
		t.Fatalf("binary = %s, %v; want the cached %s", got, err, used)
	}
	r.prune()
	for _, kept := range []string{used, recent} {
		if _, err := os.Stat(kept); err != nil {
			t.Errorf("%s was deleted: %v", filepath.Base(kept), err)
		}
	}
	if _, err := os.Stat(unused); !os.IsNotExist(err) {
		t.Errorf("an entry unused for %v is still there: %v", 2*keepUnused, err)
	}
}
