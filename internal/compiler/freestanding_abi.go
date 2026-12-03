package compiler

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"go/types"
)

const freestandingABIVersion = 1

// FreestandingABIValue is a fixed-width value at the external C boundary.
type FreestandingABIValue struct {
	GoType  string `json:"goType"`
	NimType string `json:"nimType"`
	CType   string `json:"cType"`
	Bits    uint8  `json:"bits"`
	Signed  bool   `json:"signed"`
}

// FreestandingABIEntry is an externally callable, runtime-free procedure.
type FreestandingABIEntry struct {
	GoName            string                 `json:"goName"`
	Symbol            string                 `json:"symbol"`
	CallingConvention string                 `json:"callingConvention"`
	Parameters        []FreestandingABIValue `json:"parameters"`
	Result            FreestandingABIValue   `json:"result"`
}

// FreestandingABIManifest is the stable build artifact consumed by external
// startup and linker integration. Product branding is deliberately absent.
type FreestandingABIManifest struct {
	Version             uint32                 `json:"version"`
	Target              string                 `json:"target"`
	TargetProfileDigest string                 `json:"targetProfileDigest"`
	ObjectFormat        string                 `json:"objectFormat"`
	Architecture        string                 `json:"architecture"`
	Runtime             TargetRuntimeContract  `json:"runtime"`
	Entries             []FreestandingABIEntry `json:"entries"`
}

func makeFreestandingABIEntry(pkg *types.Package) (FreestandingABIEntry, error) {
	function, _ := pkg.Scope().Lookup("Result").(*types.Func)
	if function == nil {
		return FreestandingABIEntry{}, fmt.Errorf("freestanding ABI entry Result is missing")
	}
	signature, _ := function.Type().(*types.Signature)
	if signature == nil || signature.Params().Len() != 0 || signature.Results().Len() != 1 {
		return FreestandingABIEntry{}, fmt.Errorf("freestanding ABI entry Result has an invalid signature")
	}
	result, err := freestandingABIValue(pkg, signature.Results().At(0).Type())
	if err != nil {
		return FreestandingABIEntry{}, err
	}
	return FreestandingABIEntry{
		GoName:            "Result",
		Symbol:            callableName(function),
		CallingConvention: "cdecl",
		Parameters:        []FreestandingABIValue{},
		Result:            result,
	}, nil
}

func freestandingABIValue(pkg *types.Package, typ types.Type) (FreestandingABIValue, error) {
	basic, ok := types.Unalias(typ).Underlying().(*types.Basic)
	if !ok {
		return FreestandingABIValue{}, fmt.Errorf("freestanding ABI type %s is not a fixed-width scalar", typ)
	}
	var nimType, cType string
	var bits uint8
	var signed bool
	switch basic.Kind() {
	case types.Bool:
		nimType, cType, bits = "bool", "uint8_t", 8
	case types.Int8:
		nimType, cType, bits, signed = "int8", "int8_t", 8, true
	case types.Int16:
		nimType, cType, bits, signed = "int16", "int16_t", 16, true
	case types.Int32:
		nimType, cType, bits, signed = "int32", "int32_t", 32, true
	case types.Int64:
		nimType, cType, bits, signed = "int64", "int64_t", 64, true
	case types.Uint8:
		nimType, cType, bits = "uint8", "uint8_t", 8
	case types.Uint16:
		nimType, cType, bits = "uint16", "uint16_t", 16
	case types.Uint32:
		nimType, cType, bits = "uint32", "uint32_t", 32
	case types.Uint64:
		nimType, cType, bits = "uint64", "uint64_t", 64
	default:
		return FreestandingABIValue{}, fmt.Errorf("freestanding ABI type %s is not a fixed-width scalar", typ)
	}
	return FreestandingABIValue{
		GoType: types.TypeString(typ, func(other *types.Package) string {
			if other == pkg {
				return ""
			}
			return other.Path()
		}),
		NimType: nimType,
		CType:   cType,
		Bits:    bits,
		Signed:  signed,
	}, nil
}

func encodeFreestandingABI(profile loadedTargetProfile, entry FreestandingABIEntry, architecture string) ([]byte, string, error) {
	manifest := FreestandingABIManifest{
		Version:             freestandingABIVersion,
		Target:              profile.Profile.Target,
		TargetProfileDigest: profile.Digest,
		ObjectFormat:        "ELF relocatable",
		Architecture:        architecture,
		Runtime:             profile.Profile.effectiveRuntimeContract(),
		Entries:             []FreestandingABIEntry{entry},
	}
	encoded, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return nil, "", err
	}
	encoded = append(encoded, '\n')
	sum := sha256.Sum256(encoded)
	return encoded, "sha256:" + hex.EncodeToString(sum[:]), nil
}

func freestandingCHeader(entry FreestandingABIEntry) []byte {
	return []byte(fmt.Sprintf(`#ifndef FREESTANDING_ABI_H_INCLUDED
#define FREESTANDING_ABI_H_INCLUDED

#include <stdint.h>

#ifdef __cplusplus
extern "C" {
#endif

%s %s(void);

#ifdef __cplusplus
}
#endif

#endif
`, entry.Result.CType, entry.Symbol))
}
