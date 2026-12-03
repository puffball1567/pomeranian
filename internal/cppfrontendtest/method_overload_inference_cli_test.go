package cppfrontendtest

import (
	"bytes"
	"go-to-nim/internal/sourcecli"
	"testing"
)

func TestCPPFrontendMethodOverloadInferenceCLI(t *testing.T) {
	var out, diagnostic bytes.Buffer
	if err := sourcecli.Run("pomeranian", []string{"-frontend", buildFrontend(t), "-executable", "../../examples/method-overload-inference.kirsrc"}, nil, &out, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(out.Bytes()), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
}
