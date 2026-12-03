// Package sourcecompiler connects the independent C++ frontend to KIR output.
package sourcecompiler

import (
	"context"
	"encoding/json"
	"fmt"
	"go-to-nim/internal/cppdefine"
	"go-to-nim/internal/kenbichecks"
	"go-to-nim/kir"
	"io"
	"path/filepath"
)

type Options struct {
	BoxSlots                      *uint32
	Frontend                      string
	SourceFile                    string
	ModuleRoot                    string
	Emit                          string
	Library                       string
	Header                        bool
	CABIHeader                    bool
	Executable                    bool
	PointerBits                   int
	DataModel                     string
	CPPBindings                   string
	CPPDefines                    []string
	Kenbi                         string
	KenbiChecks                   kenbichecks.Set
	KenbiReviewLog                io.Writer
	KenbiIncludeDirs              []string
	KenbiTarget                   string
	KenbiSysroot                  string
	Freestanding                  bool
	FreestandingMaxArrayElements  uint64
	FreestandingMaxRecordFields   uint64
	FreestandingMaxCallDepth      uint64
	FreestandingMaxLoopIterations uint64
}

func (o Options) Validate() error {
	if _, err := cppdefine.Parse(o.CPPDefines); err != nil {
		return err
	}
	if o.BoxSlots != nil && (*o.BoxSlots > 4096 || o.Freestanding) {
		return fmt.Errorf("-box-slots requires hosted output and a capacity of 0..4096")
	}
	if o.ModuleRoot != "" && o.SourceFile == "" {
		return fmt.Errorf("-module-root requires a source filename")
	}
	bits, err := kir.DataModelPointerBits(o.DataModel)
	if err != nil {
		return err
	}
	if bits != 0 && o.PointerBits != 0 && bits != o.PointerBits {
		return fmt.Errorf("data model and pointer width disagree")
	}
	if o.PointerBits != 0 && o.PointerBits != 32 && o.PointerBits != 64 {
		return fmt.Errorf("-pointer-bits must be 32 or 64 when specified")
	}
	if o.Frontend == "" {
		return fmt.Errorf("-frontend must name an existing checked C++ frontend executable")
	}
	if o.Emit != "cpp" && o.Emit != "kir" {
		return fmt.Errorf("-emit must be cpp or kir")
	}
	if o.Header && (o.Library == "" || o.Emit != "cpp") {
		return fmt.Errorf("-header requires -library and -emit cpp")
	}
	if o.CABIHeader && (o.Library == "" || o.Emit != "cpp" || o.Header) {
		return fmt.Errorf("-cabi-header requires -library and -emit cpp, without -header")
	}
	if o.Executable && (o.Library != "" || o.Emit != "cpp") {
		return fmt.Errorf("-executable requires -emit cpp without -library")
	}
	if o.Freestanding && (o.Library != "" || o.Executable || o.CPPBindings != "") {
		return fmt.Errorf("-freestanding requires a standalone core without -library, -executable or -cpp-bindings")
	}
	if o.FreestandingMaxArrayElements != 0 && !o.Freestanding {
		return fmt.Errorf("-freestanding-max-array-elements requires -freestanding")
	}
	if o.FreestandingMaxRecordFields != 0 && !o.Freestanding {
		return fmt.Errorf("-freestanding-max-record-fields requires -freestanding")
	}
	if o.FreestandingMaxCallDepth != 0 && !o.Freestanding {
		return fmt.Errorf("-freestanding-max-call-depth requires -freestanding")
	}
	if o.FreestandingMaxLoopIterations != 0 && !o.Freestanding {
		return fmt.Errorf("-freestanding-max-loop-iterations requires -freestanding")
	}
	return nil
}

// CPPDefinitionFlags converts validated definitions into the joined -D form.
func (o Options) CPPDefinitionFlags() []string {
	flags := make([]string, len(o.CPPDefines))
	for i, definition := range o.CPPDefines {
		flags[i] = "-D" + definition
	}
	return flags
}

const SourceLimit = 1024 * 1024
const outputLimit = 64 * 1024 * 1024

// Generate supports internal consumers that manage native verification
// separately. Explicit source and project obligations are still enforced.
func Generate(ctx context.Context, o Options, input io.Reader) ([]byte, error) {
	module, err := loadModule(ctx, o, input)
	if err != nil {
		return nil, err
	}
	if module.NeedsSourceKenbi() {
		return emitVerifiedSource(ctx, o, module)
	}
	return Emit(o, module)
}

// GenerateChecked verifies the implementation before returning any public output.
func GenerateChecked(ctx context.Context, o Options, input io.Reader) ([]byte, error) {
	module, err := loadModule(ctx, o, input)
	if err != nil {
		return nil, err
	}
	return emitVerifiedSource(ctx, o, module)
}

type Implementation struct {
	CPP               []byte
	Checks            kenbichecks.Set
	ReviewNotes       []string
	LockOrders        []kenbichecks.LockOrder
	LockRequirements  []kenbichecks.LockRequirement
	ReallocCount      int
	UnsafeReviewCount int
	NativeMutexes     bool
	MoveContracts     int
	OwnsContracts     int
	OverlayContracts  int
	ContractPackages  []kenbichecks.ContractPackage
	BoxCopy           bool
	BoxMem            bool
	BoxAllocator      bool
	FreesParameters   int
	BoxAdoptionIDs    []string
	BoxFinallyIDs     []string
	BoxEscapeIDs      []string
	BoxMove           bool
	BoxRAII           bool
	CallTargetSets    int
	BackwardLoops     int
	TerminalPaths     int
	VariantPayloads   []string
	ArrayArenas       []kenbichecks.ArenaUse
}

// GenerateForNativeCheck prepares an implementation for the mandatory native
// gate, which verifies all selected axes using the native compiler flags.
func GenerateForNativeCheck(ctx context.Context, o Options) (Implementation, error) {
	if o.Emit != "cpp" || o.Header || o.CABIHeader {
		return Implementation{}, fmt.Errorf("native verification requires C++ implementation output")
	}
	module, err := loadModule(ctx, o, nil)
	if err != nil {
		return Implementation{}, err
	}
	checks, err := module.SourceKenbiChecks()
	if err != nil {
		return Implementation{}, err
	}
	cpp, err := Emit(o, module)
	moves, owns := module.KenbiOwnershipContractCounts()
	return Implementation{CPP: cpp, Checks: checks, ReviewNotes: module.KenbiReviewNotes(), LockOrders: module.KenbiLockOrders(),
		NativeMutexes: module.UsesNativeMutexes(), LockRequirements: module.KenbiLockRequirements(),
		ReallocCount:      module.KenbiReallocCount(),
		UnsafeReviewCount: module.KenbiUnsafeReviewCount(),
		MoveContracts:     moves, OwnsContracts: owns, OverlayContracts: module.KenbiOwnershipOverlayCount(),
		ContractPackages: module.KenbiContractPackages(), BoxCopy: module.HasKenbiBoxCopy(),
		BoxMem: module.HasKenbiBoxMem(), BoxAllocator: module.HasKenbiBoxAllocator(),
		FreesParameters: module.KenbiFreesCount(), BoxAdoptionIDs: module.KenbiBoxAdoptionIDs(),
		BoxFinallyIDs: module.KenbiBoxFinallyIDs(), BoxEscapeIDs: module.KenbiBoxEscapeIDs(),
		BoxMove: module.HasKenbiBoxMove(), BoxRAII: module.HasKenbiBoxRAII(),
		CallTargetSets: module.KenbiCallsCount(), BackwardLoops: module.KenbiBackwardLoopCount(),
		TerminalPaths: module.KenbiTerminalCount(), VariantPayloads: module.KenbiVariantPayloads(),
		ArrayArenas: module.KenbiArrayArenas()}, err
}

func loadModule(ctx context.Context, o Options, input io.Reader) (kir.Module, error) {
	if err := o.Validate(); err != nil {
		return kir.Module{}, err
	}
	catalog, err := readBindings(o.CPPBindings)
	if err != nil {
		return kir.Module{}, err
	}
	data, err := runFrontend(ctx, o, input, catalog, nil)
	if err != nil {
		return kir.Module{}, err
	}
	// Build-owned metadata must be attached before semantic validation. The
	// checked Emit path rejects conflicting frontend metadata, then validates
	// the complete module; no unvalidated KIR is returned to the caller.
	var module kir.Module
	if err := json.Unmarshal(data, &module); err != nil {
		return kir.Module{}, fmt.Errorf("invalid frontend KIR: %w", err)
	}
	module, err = withBoxSlots(module, o.BoxSlots)
	if err != nil {
		return kir.Module{}, err
	}
	root := ""
	if o.CPPBindings != "" {
		root = filepath.Dir(o.CPPBindings)
	}
	module, err = kir.VerifyCPPImports(ctx, module, kir.CPPVerificationOptions{Kenbi: o.Kenbi, IncludeRoot: root})
	if err != nil {
		return kir.Module{}, fmt.Errorf("C++ import verification: %w", err)
	}
	module, err = withKenbiChecks(module, o.KenbiChecks)
	if err != nil {
		return kir.Module{}, err
	}
	if err := kir.Validate(module); err != nil {
		return kir.Module{}, fmt.Errorf("invalid frontend KIR: %w", err)
	}
	return module, nil
}

// Emit validates the requested mode even when called without the process driver.
func Emit(o Options, module kir.Module) ([]byte, error) {
	if err := o.Validate(); err != nil {
		return nil, err
	}
	if module.Library != (o.Library != "") {
		return nil, fmt.Errorf("frontend KIR mode does not match requested library mode")
	}
	bits := o.PointerBits
	if o.DataModel != "" {
		bits, _ = kir.DataModelPointerBits(o.DataModel)
	}
	if module.DataModel != o.DataModel {
		return nil, fmt.Errorf("frontend KIR data model does not match requested target")
	}
	if int(module.PointerBits) != bits {
		return nil, fmt.Errorf("frontend KIR pointer width does not match requested target")
	}
	module, err := withBoxSlots(module, o.BoxSlots)
	if err != nil {
		return nil, err
	}
	module, err = withKenbiChecks(module, o.KenbiChecks)
	if err != nil {
		return nil, err
	}
	if err := kir.Validate(module); err != nil {
		return nil, err
	}
	if o.Freestanding {
		if err := validateFreestandingCore(module, freestandingLimits{o.FreestandingMaxArrayElements, o.FreestandingMaxRecordFields}); err != nil {
			return nil, err
		}
		if o.FreestandingMaxCallDepth != 0 {
			if err := validateFreestandingCallDepth(module, o.FreestandingMaxCallDepth); err != nil {
				return nil, err
			}
		}
		if o.FreestandingMaxLoopIterations != 0 {
			module = instrumentFreestandingLoops(module, o.FreestandingMaxLoopIterations)
			if err := kir.Validate(module); err != nil {
				return nil, fmt.Errorf("instrumented freestanding KIR: %w", err)
			}
		}
	}
	if o.Library != "" {
		artifact, err := kir.EmitLibrary(module, kir.BackendCPP, o.Library)
		if err != nil {
			return nil, err
		}
		if o.Emit == "kir" {
			data, _, err := kir.Encode(module)
			return data, err
		}
		if o.Header {
			return artifact.Header, nil
		}
		if o.CABIHeader {
			return kir.EmitCABIHeader(module)
		}
		return artifact.Source, nil
	}
	if o.Emit == "kir" {
		data, _, err := kir.Encode(module)
		return data, err
	}
	if o.Executable {
		return kir.EmitExecutable(module, kir.BackendCPP)
	}
	return kir.EmitCPP(module)
}
