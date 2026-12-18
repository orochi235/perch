package main

import (
	"io"
	"strings"
	"testing"
)

func TestAStrayArgumentFailsWithoutBuilding(t *testing.T) {
	t.Chdir(t.TempDir())
	var stderr strings.Builder
	if got := run([]string{"extra", "-o", "elsewhere"}, io.Discard, &stderr); got != 2 {
		t.Errorf("status = %d, want 2", got)
	}
	if !strings.Contains(stderr.String(), "unexpected argument: extra") {
		t.Errorf("stderr = %q, want it to name the argument", stderr.String())
	}
}
