package install

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/orochi235/perch/v2/internal/files"
)

// icnsSizes are the five point sizes macOS wants, each at 1x and 2x.
var icnsSizes = []int{16, 32, 128, 256, 512}

// BuildICNS renders srcPNG into the ten renditions macOS expects and packs them
// into destICNS. iconutil insists on a directory named *.iconset, so the
// scratch directory is made inside its own temp dir rather than beside dest.
// Artwork that is not square is refused: sips would stretch it to fit.
func BuildICNS(ctx context.Context, srcPNG, destICNS string) error {
	tmp, err := os.MkdirTemp("", "perch-iconset-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)

	// Every sips reads one copy, or artwork saved meanwhile would be in only some
	// of the sizes.
	body, err := files.ReadRegular(srcPNG)
	if err != nil {
		return err
	}
	src := filepath.Join(tmp, filepath.Base(srcPNG))
	if err := os.WriteFile(src, body, 0o600); err != nil {
		return err
	}
	width, height, err := pixelSize(ctx, src)
	if err != nil {
		return err
	}
	if width != height {
		return fmt.Errorf("%s is %sx%s pixels; an app icon has to be square", srcPNG, width, height)
	}
	iconset := filepath.Join(tmp, "icon.iconset")
	if err := os.MkdirAll(iconset, 0o755); err != nil {
		return err
	}
	for _, size := range icnsSizes {
		for _, scale := range []int{1, 2} {
			px := size * scale
			name := fmt.Sprintf("icon_%dx%d.png", size, size)
			if scale == 2 {
				name = fmt.Sprintf("icon_%dx%d@2x.png", size, size)
			}
			out, err := toolOutput(ctx, "sips",
				"-z", strconv.Itoa(px), strconv.Itoa(px), src,
				"--out", filepath.Join(iconset, name))
			if err != nil {
				return fmt.Errorf("sips %dx%d: %w: %s", px, px, err, out)
			}
		}
	}
	if err := os.MkdirAll(filepath.Dir(destICNS), 0o755); err != nil {
		return err
	}
	out, err := toolOutput(ctx, "iconutil", "-c", "icns", iconset, "-o", destICNS)
	if err != nil {
		return fmt.Errorf("iconutil: %w: %s", err, out)
	}
	return nil
}

// pixelSize is an image's size as sips prints it, which for a file that is no
// image is "<nil>" twice; rendering that one is what reports it.
func pixelSize(ctx context.Context, src string) (width, height string, err error) {
	out, err := toolOutput(ctx, "sips", "-g", "pixelWidth", "-g", "pixelHeight", src)
	if err != nil {
		return "", "", fmt.Errorf("sips: %w: %s", err, out)
	}
	for _, line := range strings.Split(string(out), "\n") {
		if v, ok := strings.CutPrefix(line, "  pixelWidth: "); ok {
			width = v
		} else if v, ok := strings.CutPrefix(line, "  pixelHeight: "); ok {
			height = v
		}
	}
	return width, height, nil
}
