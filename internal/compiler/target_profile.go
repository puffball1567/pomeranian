package compiler

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

const (
	targetProfileVersion               = 2
	runtimeTargetProfileVersion        = 3
	fixedArenaMinimumBytes      uint64 = 256
)

// TargetProfile contains the resolved limits compiled into a strict embedded
// artifact. Version 2 and 3 limits are portable unsigned 32-bit quantities.
type TargetProfile struct {
	Version   uint32                 `json:"version"`
	Target    string                 `json:"target"`
	Runtime   *TargetRuntimeContract `json:"runtime,omitempty"`
	Memory    TargetMemoryLimits     `json:"memory"`
	Execution TargetExecutionLimits  `json:"execution"`
}

// TargetRuntimeContract declares the execution environment that the native
// artifact may depend on. Version 2 profiles implicitly use hosted ARC. Version
// 3 makes that dependency explicit and adds the bounded freestanding contract.
type TargetRuntimeContract struct {
	Model           string `json:"model"`
	MemoryManager   string `json:"memoryManager"`
	OperatingSystem string `json:"operatingSystem"`
	LibC            string `json:"libc"`
	Startup         string `json:"startup"`
	Exceptions      string `json:"exceptions"`
}

// TargetMemoryLimits bounds compiler-owned managed storage.
type TargetMemoryLimits struct {
	Allocator                string `json:"allocator"`
	ArenaBytes               uint64 `json:"arenaBytes"`
	MaxStaticBytes           uint64 `json:"maxStaticBytes"`
	MaxStackBytes            uint64 `json:"maxStackBytes"`
	MaxObjects               uint64 `json:"maxObjects"`
	MaxSliceBytes            uint64 `json:"maxSliceBytes"`
	MaxMapEntries            uint64 `json:"maxMapEntries"`
	MaxOwnershipDepth        uint64 `json:"maxOwnershipDepth"`
	AllowAllocationAfterInit bool   `json:"allowAllocationAfterInit"`
}

// TargetExecutionLimits bounds source-level work before target WCET analysis.
type TargetExecutionLimits struct {
	MaxLoopIterations  uint64 `json:"maxLoopIterations"`
	MaxOperationBudget uint64 `json:"maxOperationBudget"`
}

type loadedTargetProfile struct {
	Profile   TargetProfile
	Canonical []byte
	Digest    string
}

type targetProfileInput struct {
	Version   *uint32               `json:"version"`
	Target    *string               `json:"target"`
	Runtime   *targetRuntimeInput   `json:"runtime"`
	Memory    *targetMemoryInput    `json:"memory"`
	Execution *targetExecutionInput `json:"execution"`
}

type targetRuntimeInput struct {
	Model           *string `json:"model"`
	MemoryManager   *string `json:"memoryManager"`
	OperatingSystem *string `json:"operatingSystem"`
	LibC            *string `json:"libc"`
	Startup         *string `json:"startup"`
	Exceptions      *string `json:"exceptions"`
}

type targetMemoryInput struct {
	Allocator                *string `json:"allocator"`
	ArenaBytes               *uint64 `json:"arenaBytes"`
	MaxStaticBytes           *uint64 `json:"maxStaticBytes"`
	MaxStackBytes            *uint64 `json:"maxStackBytes"`
	MaxObjects               *uint64 `json:"maxObjects"`
	MaxSliceBytes            *uint64 `json:"maxSliceBytes"`
	MaxMapEntries            *uint64 `json:"maxMapEntries"`
	MaxOwnershipDepth        *uint64 `json:"maxOwnershipDepth"`
	AllowAllocationAfterInit *bool   `json:"allowAllocationAfterInit"`
}

type targetExecutionInput struct {
	MaxLoopIterations  *uint64 `json:"maxLoopIterations"`
	MaxOperationBudget *uint64 `json:"maxOperationBudget"`
}

func loadTargetProfile(path string) (loadedTargetProfile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return loadedTargetProfile{}, fmt.Errorf("%s: read target profile: %w", path, err)
	}
	if err := rejectDuplicateJSONKeys(data); err != nil {
		return loadedTargetProfile{}, fmt.Errorf("%s: invalid target profile: %w", path, err)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var input targetProfileInput
	if err := decoder.Decode(&input); err != nil {
		return loadedTargetProfile{}, fmt.Errorf("%s: invalid target profile: %w", path, err)
	}
	if err := requireJSONEOF(decoder); err != nil {
		return loadedTargetProfile{}, fmt.Errorf("%s: invalid target profile: %w", path, err)
	}
	profile, err := resolveTargetProfile(input)
	if err != nil {
		return loadedTargetProfile{}, fmt.Errorf("%s: invalid target profile: %w", path, err)
	}
	canonical, err := json.Marshal(profile)
	if err != nil {
		return loadedTargetProfile{}, fmt.Errorf("%s: canonicalize target profile: %w", path, err)
	}
	sum := sha256.Sum256(canonical)
	return loadedTargetProfile{
		Profile:   profile,
		Canonical: canonical,
		Digest:    "sha256:" + hex.EncodeToString(sum[:]),
	}, nil
}

func resolveTargetProfile(input targetProfileInput) (TargetProfile, error) {
	if input.Version == nil {
		return TargetProfile{}, fmt.Errorf("missing required field version")
	}
	if *input.Version != targetProfileVersion && *input.Version != runtimeTargetProfileVersion {
		return TargetProfile{}, fmt.Errorf("version must be %d or %d", targetProfileVersion, runtimeTargetProfileVersion)
	}
	if input.Target == nil || !validTargetName(*input.Target) {
		return TargetProfile{}, fmt.Errorf("target must be a portable identifier")
	}
	if input.Memory == nil {
		return TargetProfile{}, fmt.Errorf("missing required object memory")
	}
	if input.Execution == nil {
		return TargetProfile{}, fmt.Errorf("missing required object execution")
	}
	var runtimeContract *TargetRuntimeContract
	if *input.Version == targetProfileVersion {
		if input.Runtime != nil {
			return TargetProfile{}, fmt.Errorf("runtime is available only in version %d", runtimeTargetProfileVersion)
		}
	} else {
		if input.Runtime == nil {
			return TargetProfile{}, fmt.Errorf("missing required object runtime")
		}
		resolved, err := resolveTargetRuntime(*input.Runtime)
		if err != nil {
			return TargetProfile{}, err
		}
		runtimeContract = &resolved
	}
	memory := input.Memory
	if memory.Allocator == nil {
		return TargetProfile{}, fmt.Errorf("missing required field memory.allocator")
	}
	if *memory.Allocator != "fixed-arena" {
		return TargetProfile{}, fmt.Errorf("memory.allocator must be fixed-arena")
	}
	if memory.AllowAllocationAfterInit == nil {
		return TargetProfile{}, fmt.Errorf("missing required field memory.allowAllocationAfterInit")
	}
	arenaBytes, err := requiredLimit("memory.arenaBytes", memory.ArenaBytes)
	if err != nil {
		return TargetProfile{}, err
	}
	maxStaticBytes, err := requiredLimit("memory.maxStaticBytes", memory.MaxStaticBytes)
	if err != nil {
		return TargetProfile{}, err
	}
	maxStackBytes, err := requiredLimit("memory.maxStackBytes", memory.MaxStackBytes)
	if err != nil {
		return TargetProfile{}, err
	}
	maxObjects, err := requiredLimit("memory.maxObjects", memory.MaxObjects)
	if err != nil {
		return TargetProfile{}, err
	}
	maxSliceBytes, err := requiredLimit("memory.maxSliceBytes", memory.MaxSliceBytes)
	if err != nil {
		return TargetProfile{}, err
	}
	maxMapEntries, err := requiredLimit("memory.maxMapEntries", memory.MaxMapEntries)
	if err != nil {
		return TargetProfile{}, err
	}
	maxOwnershipDepth, err := requiredLimit("memory.maxOwnershipDepth", memory.MaxOwnershipDepth)
	if err != nil {
		return TargetProfile{}, err
	}
	maxLoopIterations, err := requiredLimit("execution.maxLoopIterations", input.Execution.MaxLoopIterations)
	if err != nil {
		return TargetProfile{}, err
	}
	maxOperationBudget, err := requiredLimit("execution.maxOperationBudget", input.Execution.MaxOperationBudget)
	if err != nil {
		return TargetProfile{}, err
	}
	if arenaBytes < fixedArenaMinimumBytes {
		return TargetProfile{}, fmt.Errorf("memory.arenaBytes must be at least %d", fixedArenaMinimumBytes)
	}
	if maxStaticBytes < arenaBytes {
		return TargetProfile{}, fmt.Errorf("memory.maxStaticBytes must not be smaller than memory.arenaBytes")
	}
	if maxSliceBytes > arenaBytes {
		return TargetProfile{}, fmt.Errorf("memory.maxSliceBytes must not exceed memory.arenaBytes")
	}
	if maxOwnershipDepth > maxObjects {
		return TargetProfile{}, fmt.Errorf("memory.maxOwnershipDepth must not exceed memory.maxObjects")
	}
	if maxLoopIterations > maxOperationBudget {
		return TargetProfile{}, fmt.Errorf("execution.maxLoopIterations must not exceed execution.maxOperationBudget")
	}
	return TargetProfile{
		Version: *input.Version,
		Target:  *input.Target,
		Runtime: runtimeContract,
		Memory: TargetMemoryLimits{
			Allocator:                *memory.Allocator,
			ArenaBytes:               arenaBytes,
			MaxStaticBytes:           maxStaticBytes,
			MaxStackBytes:            maxStackBytes,
			MaxObjects:               maxObjects,
			MaxSliceBytes:            maxSliceBytes,
			MaxMapEntries:            maxMapEntries,
			MaxOwnershipDepth:        maxOwnershipDepth,
			AllowAllocationAfterInit: *memory.AllowAllocationAfterInit,
		},
		Execution: TargetExecutionLimits{
			MaxLoopIterations:  maxLoopIterations,
			MaxOperationBudget: maxOperationBudget,
		},
	}, nil
}

func resolveTargetRuntime(input targetRuntimeInput) (TargetRuntimeContract, error) {
	fields := []struct {
		name  string
		value *string
	}{
		{"runtime.model", input.Model},
		{"runtime.memoryManager", input.MemoryManager},
		{"runtime.operatingSystem", input.OperatingSystem},
		{"runtime.libc", input.LibC},
		{"runtime.startup", input.Startup},
		{"runtime.exceptions", input.Exceptions},
	}
	for _, field := range fields {
		if field.value == nil {
			return TargetRuntimeContract{}, fmt.Errorf("missing required field %s", field.name)
		}
	}
	contract := TargetRuntimeContract{
		Model:           *input.Model,
		MemoryManager:   *input.MemoryManager,
		OperatingSystem: *input.OperatingSystem,
		LibC:            *input.LibC,
		Startup:         *input.Startup,
		Exceptions:      *input.Exceptions,
	}
	var required TargetRuntimeContract
	switch contract.Model {
	case "hosted":
		required = hostedRuntimeContract()
	case "freestanding":
		required = TargetRuntimeContract{
			Model:           "freestanding",
			MemoryManager:   "none",
			OperatingSystem: "none",
			LibC:            "none",
			Startup:         "external",
			Exceptions:      "disabled",
		}
	default:
		return TargetRuntimeContract{}, fmt.Errorf("runtime.model must be hosted or freestanding")
	}
	if contract != required {
		return TargetRuntimeContract{}, fmt.Errorf(
			"runtime.model %s requires memoryManager=%s, operatingSystem=%s, libc=%s, startup=%s, exceptions=%s",
			required.Model, required.MemoryManager, required.OperatingSystem, required.LibC, required.Startup, required.Exceptions,
		)
	}
	return contract, nil
}

func hostedRuntimeContract() TargetRuntimeContract {
	return TargetRuntimeContract{
		Model:           "hosted",
		MemoryManager:   "arc",
		OperatingSystem: "required",
		LibC:            "required",
		Startup:         "nim",
		Exceptions:      "enabled",
	}
}

func (profile TargetProfile) effectiveRuntimeContract() TargetRuntimeContract {
	if profile.Runtime == nil {
		return hostedRuntimeContract()
	}
	return *profile.Runtime
}

func requiredLimit(name string, value *uint64) (uint64, error) {
	if value == nil {
		return 0, fmt.Errorf("missing required field %s", name)
	}
	if *value == 0 {
		return 0, fmt.Errorf("%s must be positive", name)
	}
	if *value > uint64(^uint32(0)) {
		return 0, fmt.Errorf("%s exceeds the target-profile portable uint32 limit", name)
	}
	return *value, nil
}

func validTargetName(value string) bool {
	if value == "" || len(value) > 64 {
		return false
	}
	for _, r := range value {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("._-", r) {
			continue
		}
		return false
	}
	return true
}

func requireJSONEOF(decoder *json.Decoder) error {
	if _, err := decoder.Token(); err != io.EOF {
		if err == nil {
			return fmt.Errorf("multiple JSON values are not allowed")
		}
		return err
	}
	return nil
}

func rejectDuplicateJSONKeys(data []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := walkJSONValue(decoder, ""); err != nil {
		return err
	}
	return requireJSONEOF(decoder)
}

func walkJSONValue(decoder *json.Decoder, path string) error {
	token, err := decoder.Token()
	if err != nil {
		return err
	}
	delim, compound := token.(json.Delim)
	if !compound {
		return nil
	}
	switch delim {
	case '{':
		seen := make(map[string]bool)
		for decoder.More() {
			rawKey, err := decoder.Token()
			if err != nil {
				return err
			}
			key, ok := rawKey.(string)
			if !ok {
				return fmt.Errorf("object key is not a string")
			}
			keyPath := key
			if path != "" {
				keyPath = path + "." + key
			}
			if seen[key] {
				return fmt.Errorf("duplicate JSON key %q", keyPath)
			}
			seen[key] = true
			if err := walkJSONValue(decoder, keyPath); err != nil {
				return err
			}
		}
		closing, err := decoder.Token()
		if err != nil {
			return err
		}
		if closing != json.Delim('}') {
			return fmt.Errorf("invalid object terminator")
		}
	case '[':
		for decoder.More() {
			if err := walkJSONValue(decoder, path); err != nil {
				return err
			}
		}
		closing, err := decoder.Token()
		if err != nil {
			return err
		}
		if closing != json.Delim(']') {
			return fmt.Errorf("invalid array terminator")
		}
	default:
		return fmt.Errorf("unexpected JSON delimiter %q", delim)
	}
	return nil
}
