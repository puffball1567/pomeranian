package kir

import "fmt"

func sequenceSnapshotOperation(op string) bool {
	return op == "sequence-keys" || op == "sequence-values" || op == "sequence-entries"
}

func moduleUsesSequenceSnapshots(m Module) bool {
	found := false
	for _, f := range m.Functions {
		walkStatementExpressions(f.Body, func(e Expression) { found = found || sequenceSnapshotOperation(e.Op) })
	}
	return found
}

func sequenceEntryType(element Type) Type {
	return RecordType([]RecordField{{Name: "index", Type: TypeI64}, {Name: "value", Type: element}})
}

func validateSequenceSnapshot(f Function, e Expression) error {
	if !sequenceSnapshotOperation(e.Op) || len(e.Arguments) != 1 || e.Name != "" || e.Target != "" || e.Value != "" || e.Operator != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("sequence snapshot requires one receiver without unrelated metadata")
	}
	source := e.Arguments[0].Type
	element := TypeU8
	if source != TypeString {
		n, fixed, ok := ArrayInfo(source)
		if ok {
			if n > 4096 {
				return fmt.Errorf("fixed snapshot exceeds 4096 elements")
			}
			element = fixed
		} else {
			var dynamic bool
			element, dynamic = DynamicArrayInfo(source)
			if !dynamic {
				return fmt.Errorf("snapshot requires a byte string or fixed/owning array")
			}
		}
	}
	if !genericCopyValueType(f, element) {
		return fmt.Errorf("snapshot requires provably copyable values")
	}
	if e.Op == "sequence-keys" {
		element = TypeI64
	} else if e.Op == "sequence-entries" {
		element = sequenceEntryType(element)
	}
	if e.Type != DynamicArrayType(element) {
		return fmt.Errorf("snapshot result type mismatch")
	}
	return nil
}

func emitCPPSequenceSnapshot(e Expression, args []string) string {
	binding := cppArrayReadBinding(e, 0)
	if e.Arguments[0].Type == TypeString {
		binding = cppStringOperandBinding(e, 0)
	}
	mode := 0
	if e.Op == "sequence-values" {
		mode = 1
	} else if e.Op == "sequence-entries" {
		mode = 2
	}
	return fmt.Sprintf("([&]() noexcept -> %s { %s kir_snapshot_input = %s; return kir_sequence_snapshot<%s, %t, %d>(kir_snapshot_input); }())", cppType(e.Type), binding, args[0], cppType(e.Type), e.Arguments[0].Type == TypeString, mode)
}

const cppSequenceSnapshotPrelude = `
#include <cstddef>
#include <utility>
template <typename R, bool Byte, int Mode, typename Range>
static inline R kir_sequence_snapshot(const Range& input) noexcept {
  R result{};
  if (input.empty()) return result;
  result.reserve(input.size());
  for (std::size_t index = 0; index < input.size(); ++index) {
    if constexpr (Mode == 0) result.push_back(static_cast<std::int64_t>(index));
    else if constexpr (Mode == 1) {
      if constexpr (Byte) result.push_back(static_cast<std::uint8_t>(static_cast<unsigned char>(input[index])));
      else result.push_back(input[index]);
    } else {
      typename R::value_type entry{};
      entry.F0 = static_cast<std::int64_t>(index);
      if constexpr (Byte) entry.F1 = static_cast<std::uint8_t>(static_cast<unsigned char>(input[index]));
      else entry.F1 = input[index];
      result.push_back(std::move(entry));
    }
  }
  return result;
}
`
