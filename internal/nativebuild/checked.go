package nativebuild

import (
	"context"
	"fmt"
	"go-to-nim/internal/bundle"
	"go-to-nim/internal/kenbigate"
	"go-to-nim/internal/sourcecompiler"
	"io"
	"path/filepath"
)

type checkedUnit struct {
	path, digest string
	flags        []string
}

func checkSource(ctx context.Context, o Options, work string, log io.Writer) (checkedUnit, error) {
	var unit checkedUnit
	implementation, err := sourcecompiler.GenerateForNativeCheck(ctx, o.Source)
	if err != nil {
		if ctx.Err() != nil {
			return unit, fmt.Errorf("source generation: %w", ctx.Err())
		}
		return unit, err
	}
	unit.path = filepath.Join(work, "program.cpp")
	if err = kenbigate.WriteImplementation(unit.path, implementation.CPP); err != nil {
		return unit, err
	}
	unit.digest, err = bundle.Digest(unit.path)
	if err != nil {
		return unit, err
	}
	unit.flags = append([]string{"-std=c++20", fmt.Sprintf("-O%d", o.Optimize)}, o.Source.CPPDefinitionFlags()...)
	if implementation.NativeMutexes {
		unit.flags = append(unit.flags, "-pthread")
	}
	if o.Source.Freestanding {
		unit.flags = append(unit.flags, "-ffreestanding")
	}
	for _, dir := range o.IncludeDirs {
		unit.flags = append(unit.flags, "-I"+dir)
	}
	summary, err := kenbigate.Verify(ctx, kenbigate.Options{
		Tool: o.Kenbi, Files: []string{unit.path}, WorkDir: work, ClangFlags: unit.flags, Checks: implementation.Checks,
		ReviewNotes: implementation.ReviewNotes, ReviewLog: log,
		LockOrders:        implementation.LockOrders,
		LockRequirements:  implementation.LockRequirements,
		ReallocCount:      implementation.ReallocCount,
		UnsafeReviewCount: implementation.UnsafeReviewCount,
		MoveContracts:     implementation.MoveContracts,
		OwnsContracts:     implementation.OwnsContracts,
		OverlayContracts:  implementation.OverlayContracts,
		ContractPackages:  implementation.ContractPackages,
		BoxCopy:           implementation.BoxCopy,
		BoxMem:            implementation.BoxMem,
		BoxAllocator:      implementation.BoxAllocator,
		FreesParameters:   implementation.FreesParameters,
		BoxAdoptionIDs:    implementation.BoxAdoptionIDs,
		BoxFinallyIDs:     implementation.BoxFinallyIDs,
		BoxEscapeIDs:      implementation.BoxEscapeIDs,
		BoxMove:           implementation.BoxMove,
		BoxRAII:           implementation.BoxRAII,
		CallTargetSets:    implementation.CallTargetSets,
		BackwardLoops:     implementation.BackwardLoops,
		TerminalPaths:     implementation.TerminalPaths,
		VariantPayloads:   implementation.VariantPayloads,
		ArrayArenas:       implementation.ArrayArenas,
	})
	if err != nil {
		if ctx.Err() != nil {
			return unit, fmt.Errorf("native verification: %w", ctx.Err())
		}
		return unit, err
	}
	if err = unchanged(unit.path, unit.digest); err != nil {
		return unit, err
	}
	_, err = fmt.Fprintln(log, summary)
	return unit, err
}

func unchanged(path, digest string) error {
	current, err := bundle.Digest(path)
	if err != nil || current != digest {
		return fmt.Errorf("generated C++ changed during verification/build")
	}
	return nil
}
