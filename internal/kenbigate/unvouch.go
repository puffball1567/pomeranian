package kenbigate

import (
	"fmt"
	"go-to-nim/internal/kenbichecks"
	"io"
	"os"
	"path/filepath"
)

func unvouchedImplementation(files []string, reallocCount, unsafeCount int) (string, error) {
	if len(files) != 1 {
		return "", fmt.Errorf("Kenbi review markers require one generated C++ translation unit")
	}
	source, err := os.ReadFile(files[0])
	if err != nil {
		return "", err
	}
	unvouched := string(source)
	prefix := ".kenbi-unvouched-unsafe-*.cpp"
	if reallocCount != 0 {
		var count int
		unvouched, count = kenbichecks.UnvouchRealloc(unvouched)
		if count != reallocCount {
			return "", fmt.Errorf("generated C++ contains %d of %d expected @realloc markers", count, reallocCount)
		}
		prefix = ".kenbi-unvouched-realloc-*.cpp"
	}
	if unsafeCount != 0 {
		var count int
		unvouched, count = kenbichecks.UnvouchUnsafeReview(unvouched)
		if count != unsafeCount {
			return "", fmt.Errorf("generated C++ contains %d of %d expected @unsafe review markers", count, unsafeCount)
		}
	}
	// Keep the check input beside the real source, so C++ quoted includes
	// resolve from the same directory.
	check, err := os.CreateTemp(filepath.Dir(files[0]), prefix)
	if err != nil {
		return "", err
	}
	name := check.Name()
	_, writeErr := io.WriteString(check, unvouched)
	closeErr := check.Close()
	if writeErr != nil || closeErr != nil {
		os.Remove(name)
		if writeErr != nil {
			return "", writeErr
		}
		return "", closeErr
	}
	return name, nil
}
