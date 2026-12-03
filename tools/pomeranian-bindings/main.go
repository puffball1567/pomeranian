// pomeranian-bindings generates reviewed import catalogs from Clang declarations.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"go-to-nim/internal/bindingcli"
	"os"
)

func main() {
	if err := bindingcli.Run(context.Background(), os.Args[1:], os.Stdout, os.Stderr); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
