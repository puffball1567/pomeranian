// pomeranian-bootstrap builds a native-checked source distribution command bundle.
package main

import (
	"context"
	"flag"
	"fmt"
	"go-to-nim/internal/bootstrap"
	"os"
	"time"
)

func main() {
	var o bootstrap.Options
	flag.StringVar(&o.Root, "root", ".", "repository root")
	flag.StringVar(&o.Output, "out", "", "new output directory; defaults to build/pomeranian")
	flag.StringVar(&o.Kenbi, "kenbi", os.Getenv("KIR_KENBI"), "Kenbi release executable; required before native compilation")
	flag.StringVar(&o.CXX, "cxx", "clang++", "C++20 compiler executable")
	timeout := flag.Duration("timeout", 25*time.Minute, "complete bootstrap deadline")
	flag.Parse()
	if flag.NArg() != 0 || *timeout <= 0 {
		fmt.Fprintln(os.Stderr, "unexpected arguments or invalid deadline")
		os.Exit(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()
	if err := bootstrap.Build(ctx, o, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
