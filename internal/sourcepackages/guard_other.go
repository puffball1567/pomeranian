//go:build !linux

package sourcepackages

import (
	"context"
	"fmt"
	"os"
)

func acquire(context.Context, string, bool) (*os.File, error) {
	return nil, fmt.Errorf("source package installation currently requires Linux")
}
