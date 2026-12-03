package freestandingaudit

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
)

type StackUsage struct {
	FrameCount    uint64 `json:"frameCount"`
	MaxFrameBytes uint64 `json:"maxFrameBytes"`
}

// Clang emits file:line:symbol; GCC also records a column before the symbol.
var stackLocation = regexp.MustCompile(`^.+:[0-9]+:(?:[0-9]+:)?.+$`)

// InspectStackUsage accepts Clang/GCC -fstack-usage rows and fails closed on
// dynamic or unrecognized usage. This is a per-function frame check, not a
// bound on transitive call depth, interrupts, or linked objects.
func InspectStackUsage(path string, maxFrameBytes uint64) (StackUsage, error) {
	if maxFrameBytes == 0 {
		return StackUsage{}, fmt.Errorf("positive per-function stack frame limit is required")
	}
	file, err := os.Open(path)
	if err != nil {
		return StackUsage{}, fmt.Errorf("open stack-usage sidecar: %w", err)
	}
	defer file.Close()
	return parseStackUsage(file, maxFrameBytes)
}

func parseStackUsage(input io.Reader, maxFrameBytes uint64) (StackUsage, error) {
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 4096), 1<<20)
	var report StackUsage
	for scanner.Scan() {
		row := scanner.Text()
		fields := strings.Split(row, "\t")
		if len(fields) != 3 || !stackLocation.MatchString(fields[0]) || fields[2] != "static" {
			return StackUsage{}, fmt.Errorf("stack-usage row %d is not a static frame", report.FrameCount+1)
		}
		bytes, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			return StackUsage{}, fmt.Errorf("stack-usage row %d has invalid byte count", report.FrameCount+1)
		}
		report.FrameCount++
		if bytes > report.MaxFrameBytes {
			report.MaxFrameBytes = bytes
		}
		if bytes > maxFrameBytes {
			return StackUsage{}, fmt.Errorf("stack-usage row %d needs %d bytes, exceeding per-function limit %d", report.FrameCount, bytes, maxFrameBytes)
		}
	}
	if err := scanner.Err(); err != nil {
		return StackUsage{}, fmt.Errorf("read stack-usage sidecar: %w", err)
	}
	if report.FrameCount == 0 {
		return StackUsage{}, fmt.Errorf("stack-usage sidecar has no function frames")
	}
	return report, nil
}
