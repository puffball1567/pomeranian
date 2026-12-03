package runcli

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"strings"
	"testing"
)

func TestHelpAndMissingSource(t *testing.T) {
	var out, log bytes.Buffer
	if err := Run(context.Background(), []string{"-h"}, nil, &out, &log); !errors.Is(err, flag.ErrHelp) || out.Len() != 0 || !strings.Contains(log.String(), "Usage: pomec run") {
		t.Fatal("run help", err, log.String())
	}
	if err := Run(context.Background(), nil, nil, &out, &log); err == nil || out.Len() != 0 {
		t.Fatal("missing run source accepted", err)
	}
}
