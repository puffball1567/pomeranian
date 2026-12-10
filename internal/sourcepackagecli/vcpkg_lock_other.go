//go:build !linux && !darwin && !freebsd && !openbsd && !netbsd && !dragonfly

package sourcepackagecli

import (
	"context"
	"fmt"
	"os"
)

func lockVcpkgManifest(context.Context, string) (*os.File, error) {
	return nil, fmt.Errorf("pomec vcpkg management is unavailable on this platform")
}
