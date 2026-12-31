package install

import (
	"bytes"
	"context"

	"github.com/orochi235/perch/v2/internal/proc"
)

// toolOutput is proc.Run with what the command printed, for its error.
func toolOutput(ctx context.Context, name string, args ...string) ([]byte, error) {
	var out bytes.Buffer
	c := proc.Grouped(name, args...)
	c.Stdout, c.Stderr = &out, &out
	err := proc.Run(ctx, c)
	return out.Bytes(), err
}
