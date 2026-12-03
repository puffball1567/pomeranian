package kir

import (
	"fmt"
	"slices"
	"strings"
)

func validateKenbiFrees(f Function, exports []Export) error {
	if len(f.KenbiFrees) == 0 {
		return nil
	}
	if f.ForeignCPP != nil || f.ExportC || len(f.TypeParameters) != 0 ||
		slices.ContainsFunc(exports, func(e Export) bool { return e.Symbol == f.Symbol }) {
		return fmt.Errorf("KIR function %s: @frees requires a private nongeneric source function", f.Name)
	}
	seen := make(map[string]bool, len(f.KenbiFrees))
	for _, name := range f.KenbiFrees {
		if seen[name] {
			return fmt.Errorf("KIR function %s: duplicate @frees parameter %s", f.Name, name)
		}
		seen[name] = true
		if slices.Contains(f.KenbiMoves, name) {
			return fmt.Errorf("KIR function %s: @frees and @moves name the same parameter %s", f.Name, name)
		}
		index := slices.IndexFunc(f.Parameters, func(p Value) bool { return p.Name == name })
		if index < 0 {
			return fmt.Errorf("KIR function %s: @frees names an unknown parameter: %s", f.Name, name)
		}
		p := f.Parameters[index]
		if !isOwnedScalar(p.Type) || p.NoConsume || p.Ownership != OwnershipConsume {
			return fmt.Errorf("KIR function %s: @frees requires a consuming Box parameter: %s", f.Name, name)
		}
	}
	return nil
}

// KenbiFreesCount is the number of Box parameters with checked scope release.
func (m Module) KenbiFreesCount() int {
	count := 0
	for _, f := range m.Functions {
		count += len(f.KenbiFrees)
	}
	return count
}

func writeCPPBoxReleaseGuards(out *strings.Builder, f Function) {
	if len(f.KenbiFrees) == 0 {
		return
	}
	for i, parameter := range f.Parameters {
		if slices.Contains(f.KenbiFrees, parameter.Name) {
			element, _ := ownedScalarElement(parameter.Type)
			fmt.Fprintf(out, "  [[maybe_unused]] kir_box_release_guard<%s> kir_box_release_p%d{p%d};\n", cppType(element), i, i)
		}
	}
}

const cppKenbiBoxFreeSink = `
// @frees(payload)
template <typename T>
[[maybe_unused]] static void kir_release_box_payload(T* payload) noexcept {
  delete payload;
}

`

const cppKenbiBoxFreeMethod = `  void kir_release_checked() noexcept {
    T* released = storage.release();
    kir_release_box_payload(released);
  }
`

const cppKenbiBoxFreeGuard = `template <typename T> struct kir_box_release_guard {
  kir_owned_scalar<T>& owner;
  ~kir_box_release_guard() noexcept { owner.kir_release_checked(); }
};

`
