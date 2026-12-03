package sourcecompiler

import (
	"context"
	"fmt"
	"go-to-nim/internal/bundle"
	"go-to-nim/internal/kenbichecks"
	"go-to-nim/internal/kenbigate"
	"go-to-nim/kir"
	"os"
	"os/exec"
	"path/filepath"
)

func withKenbiChecks(module kir.Module, requested kenbichecks.Set) (kir.Module, error) {
	existing, err := kenbichecks.Parse(module.KenbiChecks)
	if err != nil {
		return kir.Module{}, err
	}
	module.KenbiChecks = (existing | requested).Names()
	return module, nil
}

func emitVerifiedSource(ctx context.Context, o Options, module kir.Module) ([]byte, error) {
	if o.Kenbi == "" {
		return nil, fmt.Errorf("source Kenbi verification requires -kenbi or KIR_KENBI")
	}
	tool, err := exec.LookPath(o.Kenbi)
	if err != nil {
		return nil, fmt.Errorf("source Kenbi executable: %w", err)
	}
	tool, err = filepath.Abs(tool)
	if err != nil {
		return nil, err
	}
	implementation := o
	implementation.Emit, implementation.Header, implementation.CABIHeader = "cpp", false, false
	cpp, err := Emit(implementation, module)
	if err != nil {
		return nil, err
	}
	checks, err := module.SourceKenbiChecks()
	if err != nil {
		return nil, err
	}
	moves, owns := module.KenbiOwnershipContractCounts()
	if err := checkImplementation(ctx, o, tool, Implementation{
		CPP: cpp, Checks: checks, ReviewNotes: module.KenbiReviewNotes(), LockOrders: module.KenbiLockOrders(), MoveContracts: moves, OwnsContracts: owns,
		NativeMutexes:     module.UsesNativeMutexes(),
		LockRequirements:  module.KenbiLockRequirements(),
		ReallocCount:      module.KenbiReallocCount(),
		UnsafeReviewCount: module.KenbiUnsafeReviewCount(),
		OverlayContracts:  module.KenbiOwnershipOverlayCount(),
		ContractPackages:  module.KenbiContractPackages(),
		BoxCopy:           module.HasKenbiBoxCopy(), BoxMem: module.HasKenbiBoxMem(),
		BoxAllocator:    module.HasKenbiBoxAllocator(),
		FreesParameters: module.KenbiFreesCount(),
		BoxAdoptionIDs:  module.KenbiBoxAdoptionIDs(),
		BoxFinallyIDs:   module.KenbiBoxFinallyIDs(),
		BoxEscapeIDs:    module.KenbiBoxEscapeIDs(),
		BoxMove:         module.HasKenbiBoxMove(), BoxRAII: module.HasKenbiBoxRAII(),
		CallTargetSets:  module.KenbiCallsCount(),
		BackwardLoops:   module.KenbiBackwardLoopCount(),
		TerminalPaths:   module.KenbiTerminalCount(),
		VariantPayloads: module.KenbiVariantPayloads(),
		ArrayArenas:     module.KenbiArrayArenas(),
	}); err != nil {
		return nil, err
	}
	if o.Emit == "cpp" && !o.Header && !o.CABIHeader {
		return cpp, nil
	}
	return Emit(o, module)
}

func checkImplementation(ctx context.Context, o Options, tool string, implementation Implementation) error {
	work, err := os.MkdirTemp("", "pomec-source-kenbi-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	path := filepath.Join(work, "program.cpp")
	if err := kenbigate.WriteImplementation(path, implementation.CPP); err != nil {
		return err
	}
	before, err := bundle.Digest(path)
	if err != nil {
		return err
	}
	flags := append([]string{"-std=c++20"}, o.CPPDefinitionFlags()...)
	if implementation.NativeMutexes {
		flags = append(flags, "-pthread")
	}
	if o.KenbiTarget != "" {
		flags = append(flags, "--target="+o.KenbiTarget)
	}
	if o.KenbiSysroot != "" {
		abs, err := filepath.Abs(o.KenbiSysroot)
		if err != nil {
			return err
		}
		info, err := os.Stat(abs)
		if err != nil || !info.IsDir() {
			return fmt.Errorf("Kenbi sysroot is not a directory: %s", o.KenbiSysroot)
		}
		flags = append(flags, "--sysroot="+abs)
	}
	if o.Freestanding {
		flags = append(flags, "-ffreestanding")
	}
	dirs := append([]string(nil), o.KenbiIncludeDirs...)
	if o.CPPBindings != "" {
		dirs = append(dirs, filepath.Dir(o.CPPBindings))
	}
	for _, dir := range dirs {
		abs, err := filepath.Abs(dir)
		if err != nil {
			return err
		}
		flags = append(flags, "-I"+abs)
	}
	if _, err := kenbigate.Verify(ctx, kenbigate.Options{
		Tool: tool, Files: []string{path}, WorkDir: work, ClangFlags: flags, Checks: implementation.Checks,
		ReviewNotes: implementation.ReviewNotes, ReviewLog: o.KenbiReviewLog,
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
	}); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("source Kenbi verification: %w", err)
	}
	if after, err := bundle.Digest(path); err != nil || before != after {
		return fmt.Errorf("generated C++ changed during source verification")
	}
	return ctx.Err()
}
