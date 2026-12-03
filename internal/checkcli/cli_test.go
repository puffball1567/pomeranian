package checkcli

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"strings"
	"testing"
)

func TestCheckHelpAndRejectedOutputs(t *testing.T) {
	var log bytes.Buffer
	if err := Run(context.Background(), []string{"-h"}, &log); !errors.Is(err, flag.ErrHelp) || !strings.Contains(log.String(), "Usage: pomec check") {
		t.Fatal("check help", err, log.String())
	}
	for _, args := range [][]string{nil, {"-o", "app", "main.kirsrc"}, {"-l", "ignored", "main.kirsrc"}} {
		if err := Run(context.Background(), args, &bytes.Buffer{}); err == nil {
			t.Fatal("invalid check invocation accepted", args)
		}
	}
}
