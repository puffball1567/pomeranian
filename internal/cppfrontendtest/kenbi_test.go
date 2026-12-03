package cppfrontendtest

import (
	"context"
	"go-to-nim/internal/kenbigate"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func verifyFrontendKenbi(dir string) (string, error) {
	files, err := filepath.Glob("../../frontend/cpp/*.cpp")
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	return kenbigate.Verify(ctx, kenbigate.Options{Tool: os.Getenv("KIR_KENBI"), Files: files, ClangFlags: []string{"-std=c++20", "-I../../frontend/cpp"}, WorkDir: dir})
}
func TestCPPFrontendKenbi(t *testing.T) { t.Log(kenbiSummary) }
