//go:build !linux

package nativerun

import (
	"io"
	"os/exec"
)

// The native builder rejects unsupported hosts before this path is reached.
func configureProcess(*exec.Cmd, io.Reader, io.Writer, io.Writer) {}
