package kir

import (
	"fmt"
	"strings"
)

func moduleUsesSequenceAccess(m Module) bool {
	found := false
	for _, f := range m.Functions {
		walkStatementExpressions(f.Body, func(e Expression) {
			found = found || e.Op == "sequence-at" || e.Op == "sequence-read" || sequenceFallbackAccess(e.Op) || sequenceWriteOperation(e.Op)
		})
	}
	return found
}

func sequenceFallbackAccess(op string) bool {
	return op == "sequence-at-or" || op == "sequence-read-or"
}

func validateSequenceAccess(f Function, e Expression) error {
	count := 2
	fallback := sequenceFallbackAccess(e.Op)
	if fallback {
		count = 3
	}
	if (!fallback && e.Op != "sequence-at" && e.Op != "sequence-read") || len(e.Arguments) != count || e.Name != "" || e.Target != "" || e.Value != "" || e.Operator != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("checked sequence access requires operands without unrelated metadata")
	}
	source := e.Arguments[0].Type
	element, err := checkedSequenceElement(f, source, e.Arguments[1].Type)
	if err != nil {
		return err
	}
	if e.Op == "sequence-read" && source != TypeString {
		return fmt.Errorf("sequence-read requires a byte string")
	}
	if fallback {
		if e.Arguments[2].Type != element || e.Type != element {
			return fmt.Errorf("sequence fallback and result must match the element type")
		}
	} else if e.Type != dynamicArrayResult(element) {
		return fmt.Errorf("checked access requires a matching ok/value record")
	}
	return nil
}

func checkedSequenceElement(f Function, source, index Type) (Type, error) {
	element := TypeU8
	if source != TypeString {
		n, fixed, ok := ArrayInfo(source)
		if ok {
			if n > 4096 {
				return "", fmt.Errorf("checked fixed sequence exceeds 4096 elements")
			}
			element = fixed
		} else {
			var dynamic bool
			element, dynamic = DynamicArrayInfo(source)
			if !dynamic {
				return "", fmt.Errorf("checked access requires a string or fixed/owning array")
			}
		}
	}
	if !genericCopyValueType(f, element) || !satisfiesIntegerConstraint(f, index, "integer") {
		return "", fmt.Errorf("checked access requires a copyable value and integer index")
	}
	return element, nil
}

func emitCPPSequenceAccess(e Expression, args []string) string {
	binding := cppArrayReadBinding(e, 0)
	if e.Arguments[0].Type == TypeString {
		binding = cppStringOperandBinding(e, 0)
	}
	var out strings.Builder
	fmt.Fprintf(&out, "([&]() noexcept -> %s { %s kir_sequence = %s; const auto kir_sequence_index = %s; ", cppType(e.Type), binding, args[0], args[1])
	byteAccess := e.Arguments[0].Type == TypeString
	if sequenceFallbackAccess(e.Op) {
		fallback := "auto"
		if cppStableValueOperand(e.Arguments[2]) {
			fallback = "const auto&"
		}
		fmt.Fprintf(&out, "%s kir_sequence_fallback = %s; ", fallback, args[2])
		fmt.Fprintf(&out, "const auto kir_sequence_offset = kir_sequence_position(kir_sequence.size(), kir_sequence_index, %t); ", e.Op == "sequence-at-or")
		out.WriteString("if (kir_sequence_offset >= kir_sequence.size()) return kir_sequence_fallback; ")
		fmt.Fprintf(&out, "return kir_sequence_value<%s, %t>(kir_sequence, kir_sequence_offset); }())", cppType(e.Type), byteAccess)
	} else {
		fmt.Fprintf(&out, "return kir_sequence_access<%s, %t>(kir_sequence, kir_sequence_index, %t); }())", cppType(e.Type), byteAccess, e.Op == "sequence-at")
	}
	return out.String()
}

const cppSequenceAccessPrelude = `
#include <type_traits>
#include <cstddef>
#include <utility>
template <typename I>
static inline std::size_t kir_sequence_position(std::size_t size, I index, bool relative) noexcept {
  if constexpr (std::is_signed_v<I>) {
    if (index < 0) {
      if (!relative) return size;
      const auto magnitude = static_cast<std::uint64_t>(-(index + 1)) + 1;
      return magnitude <= size ? size - static_cast<std::size_t>(magnitude) : size;
    }
  }
  const auto offset = static_cast<std::uint64_t>(index);
  return offset < size ? static_cast<std::size_t>(offset) : size;
}
template <typename T, bool Byte, typename Range>
static inline T kir_sequence_value(const Range& input, std::size_t position) noexcept {
  if constexpr (Byte) return static_cast<std::uint8_t>(static_cast<unsigned char>(input.at(position)));
  else return input.at(position);
}
template <typename R, bool Byte, typename Range, typename I>
static inline R kir_sequence_access(const Range& input, I index, bool relative) noexcept {
  const auto position = kir_sequence_position(input.size(), index, relative);
  if (position >= input.size()) return R{};
  return R{true, kir_sequence_value<decltype(R::F1), Byte>(input, position)};
}
`
