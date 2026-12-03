package cppbindings

import (
	"bytes"
	"context"
	"fmt"
	"go-to-nim/kir"
	"os/exec"
)

// Let the same C++ compiler check the actual generated exact-signature adapters.
// This catches deleted/immediate/unavailable declarations without recreating
// C++ function-address, overload or calling-convention rules in the importer.
func verifyDiscoveredSignatures(ctx context.Context, data []byte, p DiscoveryPlan, o DiscoveryOptions, args []string, cancel context.CancelFunc) error {
	c, err := Decode(bytes.NewReader(data))
	if err != nil {
		return err
	}
	selections := make([]Selection, len(p.Functions))
	for i, s := range p.Functions {
		selections[i] = Selection{Name: s.Name}
	}
	functions, err := c.Resolve([]Import{{Library: p.Library, Names: selections}}, nil)
	if err != nil {
		return err
	}
	value := kir.Expression{Op: "constant", Type: kir.TypeI64, Value: "0"}
	probe := kir.Function{Name: "DiscoveryProbe", Symbol: "cpp_discovery_probe", Result: kir.TypeI64, ExportC: true, Body: []kir.Statement{{Op: "return", Value: &value}}}
	functions = append(functions, probe)
	source, err := kir.EmitCPP(kir.Module{Version: kir.Version, Name: "cpp_discovery", Memory: kir.MemoryHosted, Entry: probe.Symbol, Functions: functions})
	if err != nil {
		return err
	}
	// Omit only the two AST-dump switches; retain the exact target/include flags.
	checking := append(append([]string(nil), args[:4]...), args[6:]...)
	command := exec.CommandContext(ctx, o.Clang, checking...)
	command.Stdin = bytes.NewReader(source)
	diagnostic := discoveryBuffer{limit: 64 << 10}
	output := discoveryBuffer{limit: 64 << 10, cancel: cancel}
	command.Stderr = &diagnostic
	command.Stdout = &output
	if err = command.Run(); err != nil {
		return fmt.Errorf("Clang binding signature validation failed: %w: %s", err, diagnostic.String())
	}
	if output.exceeded {
		return fmt.Errorf("Clang signature query output exceeds limit")
	}
	return nil
}
