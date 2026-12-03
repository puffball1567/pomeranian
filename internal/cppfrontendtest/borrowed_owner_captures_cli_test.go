package cppfrontendtest

import (
	"bytes"
	"go-to-nim/internal/sourcecli"
	"testing"
)

func TestCPPFrontendBorrowedOwnerCapturesCLI(t *testing.T) {
	var output, diagnostic bytes.Buffer
	if err := sourcecli.Run("pomeranian", []string{"-frontend", buildFrontend(t), "-executable", "../../examples/borrowed-owner-captures.kirsrc"}, nil, &output, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(output.Bytes()), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
}
