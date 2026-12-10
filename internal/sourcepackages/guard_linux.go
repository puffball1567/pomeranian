package sourcepackages

import (
	"context"
	"errors"
	"os"
	"syscall"
	"time"
)

func acquire(ctx context.Context, path string, exclusive bool) (*os.File, error) {
	flags, operation := os.O_RDONLY, syscall.LOCK_SH
	if exclusive {
		flags, operation = os.O_RDWR|os.O_CREATE, syscall.LOCK_EX
	}
	file, err := os.OpenFile(path, flags|syscall.O_NOFOLLOW, 0600)
	if err != nil {
		return nil, err
	}
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
	for {
		err = syscall.Flock(int(file.Fd()), operation|syscall.LOCK_NB)
		if err == nil {
			return file, nil
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) && !errors.Is(err, syscall.EINTR) {
			file.Close()
			return nil, err
		}
		select {
		case <-ctx.Done():
			file.Close()
			return nil, ctx.Err()
		case <-ticker.C:
		}
	}
}
