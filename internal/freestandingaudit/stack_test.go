package freestandingaudit

import (
	"strings"
	"testing"
)

func TestParseStackUsage(t *testing.T) {
	usage, err := parseStackUsage(strings.NewReader("core.cpp:3:kernel_entry\t16\tstatic\ncore.cpp:7:2:helper\t32\tstatic\n"), 32)
	if err != nil || usage.FrameCount != 2 || usage.MaxFrameBytes != 32 {
		t.Fatalf("static frames: %+v %v", usage, err)
	}
	for _, rows := range []string{
		"", "core.cpp:1:1:entry\t33\tstatic\n", "core.cpp:1:1:entry\t8\tdynamic\n",
		"core.cpp:1:1:entry\tbad\tstatic\n", "core.cpp:1:1:entry 8 static\n",
		"garbage\t8\tstatic\n",
	} {
		if _, err := parseStackUsage(strings.NewReader(rows), 32); err == nil {
			t.Fatalf("accepted invalid or over-budget stack usage %q", rows)
		}
	}
}
