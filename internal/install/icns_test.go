package install

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func requireIconTools(t *testing.T) {
	t.Helper()
	for _, tool := range []string{"sips", "iconutil"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s not on PATH", tool)
		}
	}
}

func TestBuildICNSProducesEveryRendition(t *testing.T) {
	requireIconTools(t)
	dir := t.TempDir()
	src := filepath.Join(dir, "AppIcon.png")
	writeTestPNG(t, src, 1024)

	dest := filepath.Join(dir, "app.icns")
	if err := BuildICNS(t.Context(), src, dest); err != nil {
		t.Fatalf("BuildICNS: %v", err)
	}
	info, err := os.Stat(dest)
	if err != nil {
		t.Fatalf("no icns written: %v", err)
	}
	if info.Size() == 0 {
		t.Error("icns is empty")
	}
}

func TestBuildICNSLeavesNoScratchDirectory(t *testing.T) {
	requireIconTools(t)
	dir := t.TempDir()
	src := filepath.Join(dir, "AppIcon.png")
	writeTestPNG(t, src, 512)
	if err := BuildICNS(t.Context(), src, filepath.Join(dir, "app.icns")); err != nil {
		t.Fatalf("BuildICNS: %v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.IsDir() {
			t.Errorf("left a scratch directory behind: %s", e.Name())
		}
	}
}

// sips stretches artwork to the size it is given, so a source that is not
// square would ship distorted in every rendition.
func TestBuildICNSRefusesArtworkThatIsNotSquare(t *testing.T) {
	requireIconTools(t)
	dir := t.TempDir()
	src := filepath.Join(dir, "AppIcon.png")
	writeTestPNGOf(t, src, 1024, 768)
	dest := filepath.Join(dir, "app.icns")
	err := BuildICNS(t.Context(), src, dest)
	if err == nil || !strings.Contains(err.Error(), src+" is 1024x768") {
		t.Errorf("BuildICNS: %v, want it to name the file and its size", err)
	}
	if _, err := os.Stat(dest); err == nil {
		t.Error("an icns was written from it")
	}
}

// writeTestPNG writes a square PNG with sips, so the test needs no fixture.
func writeTestPNG(t *testing.T, path string, size int) {
	t.Helper()
	writeTestPNGOf(t, path, size, size)
}

func writeTestPNGOf(t *testing.T, path string, width, height int) {
	t.Helper()
	seed := filepath.Join(t.TempDir(), "seed.png")
	if err := os.WriteFile(seed, onePixelPNG, 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("sips", "-z", strconv.Itoa(height), strconv.Itoa(width), seed, "--out", path).CombinedOutput()
	if err != nil {
		t.Fatalf("sips: %v\n%s", err, out)
	}
}

// onePixelPNG is the smallest valid PNG: 1x1, 8-bit RGB, black.
var onePixelPNG = []byte{
	0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a,
	0x00, 0x00, 0x00, 0x0d, 'I', 'H', 'D', 'R',
	0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
	0x08, 0x02, 0x00, 0x00, 0x00, 0x90, 0x77, 0x53, 0xde,
	0x00, 0x00, 0x00, 0x0c, 'I', 'D', 'A', 'T',
	0x08, 0xd7, 0x63, 0xf8, 0xcf, 0xc0, 0x00, 0x00, 0x03, 0x01, 0x01, 0x00,
	0x18, 0xdd, 0x8d, 0xb0,
	0x00, 0x00, 0x00, 0x00, 'I', 'E', 'N', 'D', 0xae, 0x42, 0x60, 0x82,
}

// Artwork can be exported again while its sizes are rendered, and they all have
// to come from one of the two.
func TestBuildICNSReadsTheArtworkOnce(t *testing.T) {
	requireIconTools(t)
	sips, err := exec.LookPath("sips")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "AppIcon.png")
	writeTestPNG(t, src, 64)
	bin := t.TempDir()
	script := "#!/bin/sh\n: > '" + src + "'\nexec '" + sips + "' \"$@\"\n"
	if err := os.WriteFile(filepath.Join(bin, "sips"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	if err := BuildICNS(t.Context(), src, filepath.Join(dir, "app.icns")); err != nil {
		t.Errorf("BuildICNS: %v, want the artwork as it was at the start", err)
	}
}
