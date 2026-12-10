package kir

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func mmioOperation(op string) bool { return op == "mmio-read" || op == "mmio-write" }

func mmioWidth(typ Type) int {
	switch typ {
	case TypeU8:
		return 1
	case TypeU16:
		return 2
	case TypeU32:
		return 4
	case TypeU64:
		return 8
	}
	return 0
}

func validateMMIOOperation(e Expression) error {
	if e.Name != "" || e.Value != "" || e.Target != "" || e.Operator != "" || e.Intrinsic != "" || len(e.TypeArguments) != 0 {
		return fmt.Errorf("invalid MMIO operation metadata")
	}
	n, typ := 1, e.Type
	if e.Op == "mmio-write" {
		n = 2
	}
	if len(e.Arguments) != n || n == 2 && e.Type != TypeVoid {
		return fmt.Errorf("invalid MMIO operand count or result")
	}
	if n == 2 {
		typ = e.Arguments[1].Type
	}
	width := mmioWidth(typ)
	if width == 0 {
		return fmt.Errorf("MMIO requires a fixed-width unsigned integer")
	}
	address := e.Arguments[0]
	value, err := strconv.ParseUint(address.Value, 10, 63)
	if address.Op != "constant" || address.Type != TypeU64 || err != nil || value == 0 || value%uint64(width) != 0 {
		return fmt.Errorf("MMIO requires a nonzero literal address aligned to its access width")
	}
	return nil
}

// MMIOAccess identifies one C function that performs exactly one volatile access.
// A nil StoreValue on a write denotes a value supplied by its caller.
type MMIOAccess struct {
	Symbol     string
	Address    uint64
	Width      int
	Mode       string
	StoreValue *uint64
}

func mmioAccess(e Expression) MMIOAccess {
	address, _ := strconv.ParseUint(e.Arguments[0].Value, 10, 63)
	access := MMIOAccess{Address: address, Mode: "read", Width: mmioWidth(e.Type)}
	if e.Op == "mmio-write" {
		operand := e.Arguments[1]
		access.Mode, access.Width = "write", mmioWidth(operand.Type)
		if operand.Op == "constant" {
			if value, err := strconv.ParseUint(operand.Value, 10, 64); err == nil && value <= 1<<63-1 {
				access.StoreValue = &value
			}
		}
	}
	access.Symbol = fmt.Sprintf("kir_mmio_%s_%d_%x", access.Mode, access.Width, address)
	if access.StoreValue != nil {
		access.Symbol += fmt.Sprintf("_value_%x", *access.StoreValue)
	}
	return access
}

func (m Module) UsesMMIO() bool {
	for _, f := range m.Functions {
		used := false
		walkStatementExpressions(f.Body, func(e Expression) { used = used || mmioOperation(e.Op) })
		if used {
			return true
		}
	}
	return false
}

func (m Module) mmioAccesses() []MMIOAccess {
	byName := map[string]MMIOAccess{}
	for _, f := range m.Functions {
		walkStatementExpressions(f.Body, func(e Expression) {
			if mmioOperation(e.Op) {
				access := mmioAccess(e)
				byName[access.Symbol] = access
			}
		})
	}
	accesses := make([]MMIOAccess, 0, len(byName))
	for _, access := range byName {
		accesses = append(accesses, access)
	}
	slices.SortFunc(accesses, func(a, b MMIOAccess) int { return strings.Compare(a.Symbol, b.Symbol) })
	return accesses
}

func (a MMIOAccess) nativeType() string { return fmt.Sprintf("uint%d_t", a.Width*8) }

func emitCPPMMIODeclarations(m Module) string {
	var out strings.Builder
	for _, access := range m.mmioAccesses() {
		result, params := "void", ""
		if access.Mode == "read" {
			result = "std::" + access.nativeType()
		} else if access.StoreValue == nil {
			params = "std::" + access.nativeType()
		}
		fmt.Fprintf(&out, "extern \"C\" %s %s(%s) noexcept;\n", result, access.Symbol, params)
	}
	return out.String()
}

func emitCPPMMIO(e Expression, args []string) string {
	access := mmioAccess(e)
	if access.Mode == "write" && access.StoreValue == nil {
		return access.Symbol + "(" + args[1] + ")"
	}
	return access.Symbol + "()"
}

// EmitMMIOC produces the C translation unit checked by configured Koichiro and
// linked alongside the C++ freestanding core. No address is evaluated here.
func EmitMMIOC(m Module) ([]byte, []MMIOAccess, error) {
	if err := Validate(m); err != nil {
		return nil, nil, err
	}
	accesses := m.mmioAccesses()
	var out strings.Builder
	out.WriteString("// Code generated from KIR. DO NOT EDIT.\n#include <stdint.h>\n")
	for _, access := range accesses {
		typ := access.nativeType()
		fmt.Fprintf(&out, "_Static_assert(UINTPTR_MAX >= 0x%xULL, \"MMIO address exceeds pointer width\");\n", access.Address)
		location := fmt.Sprintf("*(volatile %s *)0x%xULL", typ, access.Address)
		switch {
		case access.Mode == "read":
			fmt.Fprintf(&out, "%s %s(void) { return %s; }\n", typ, access.Symbol, location)
		case access.StoreValue != nil:
			fmt.Fprintf(&out, "void %s(void) { %s = %dULL; }\n", access.Symbol, location, *access.StoreValue)
		default:
			fmt.Fprintf(&out, "void %s(%s value) { %s = value; }\n", access.Symbol, typ, location)
		}
	}
	return []byte(out.String()), accesses, nil
}
