package cppbindings

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// A filtered top-level function loses its enclosing LinkageSpecDecl. Ask Clang
// whether an exact C redeclaration is legal; never decode ABI mangling to guess.
func queryDiscoveryCLinkage(ctx context.Context, p DiscoveryPlan, o DiscoveryOptions, args []string, name string) (bool, error) {
	flags := append(append([]string(nil), args[:4]...), args[6:]...)
	command := exec.CommandContext(ctx, o.Clang, flags...)
	command.Stdin = strings.NewReader(discoveryTranslationUnit(p.Header) + fmt.Sprintf("\nextern \"C\" decltype(::%s) %s;\n", name, name))
	diagnostic := discoveryBuffer{limit: 64 << 10}
	output := discoveryBuffer{limit: 64 << 10}
	command.Stdout = &output
	command.Stderr = &diagnostic
	err := command.Run()
	if ctx.Err() != nil {
		return false, ctx.Err()
	}
	return err == nil, nil
}
