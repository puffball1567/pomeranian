package kir

import "fmt"

func dynamicCollectionOperation(op string) bool {
	if dynamicExtractOperation(op) {
		return true
	}
	switch op {
	case "dynamic-reversed", "dynamic-sorted", "dynamic-slice", "dynamic-index-of", "dynamic-last-index-of", "dynamic-includes", "dynamic-splice":
		return true
	}
	return false
}

func validateDynamicCollection(e Expression) error {
	return validateDynamicCollectionForFunction(Function{}, e)
}

func validateDynamicCollectionForFunction(function Function, e Expression) error {
	if !dynamicCollectionOperation(e.Op) || len(e.Arguments) == 0 || e.Name != "" || e.Target != "" || e.Operator != "" || e.Value != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("dynamic collection operation requires operands without unrelated metadata")
	}
	element, ok := DynamicArrayInfo(e.Arguments[0].Type)
	if !ok {
		return fmt.Errorf("dynamic collection requires an Array")
	}
	if isOwnedArray(e.Arguments[0].Type) && e.Op != "dynamic-reversed" && e.Op != "dynamic-slice" {
		return fmt.Errorf("this collection operation requires copyable array elements")
	}
	switch e.Op {
	case "dynamic-splice":
		return validateDynamicSplice(e, element)
	case "dynamic-pop", "dynamic-shift", "dynamic-remove":
		return validateDynamicExtract(e, element)
	case "dynamic-sorted":
		return validateDynamicDefaultSortForFunction(function, e, element)
	case "dynamic-reversed":
		if len(e.Arguments) != 1 || e.Type != e.Arguments[0].Type {
			return fmt.Errorf("dynamic reverse requires one matching Array result")
		}
	case "dynamic-slice":
		if len(e.Arguments) > 3 || e.Type != e.Arguments[0].Type {
			return fmt.Errorf("dynamic slice requires an Array and optional start/end")
		}
		for _, a := range e.Arguments[1:] {
			if a.Type != TypeI64 {
				return fmt.Errorf("dynamic slice positions require int64")
			}
		}
	default:
		if !functionComparableValueType(function, element) {
			return fmt.Errorf("dynamic value search requires recursively comparable elements")
		}
		want := TypeI64
		if e.Op == "dynamic-includes" {
			want = TypeBool
		}
		if (len(e.Arguments) != 2 && len(e.Arguments) != 3) || e.Arguments[1].Type != element || e.Type != want {
			return fmt.Errorf("dynamic search operand/result mismatch")
		}
		if len(e.Arguments) == 3 && e.Arguments[2].Type != TypeI64 {
			return fmt.Errorf("dynamic search start requires int64")
		}
	}
	return nil
}

func emitCPPDynamicCollectionBody(e Expression, count int) string {
	if e.Op == "dynamic-splice" {
		return emitCPPDynamicSpliceBody(e)
	}
	if dynamicExtractOperation(e.Op) {
		return emitCPPDynamicExtractBody(e)
	}
	if e.Op == "dynamic-sorted" {
		return emitCPPDynamicDefaultSortBody(e)
	}
	if e.Op == "dynamic-reversed" {
		return "return kir_dynamic_reversed(kir_dynamic_arg0); "
	}
	if e.Op == "dynamic-slice" {
		start, end := "std::int64_t{0}", "std::numeric_limits<std::int64_t>::max()"
		if count >= 2 {
			start = "kir_dynamic_arg1"
		}
		if count == 3 {
			end = "kir_dynamic_arg2"
		}
		return fmt.Sprintf("return kir_dynamic_slice(kir_dynamic_arg0, %s, %s); ", start, end)
	}
	start := "std::int64_t{0}"
	if e.Op == "dynamic-last-index-of" {
		start = "std::numeric_limits<std::int64_t>::max()"
	}
	if count == 3 {
		start = "kir_dynamic_arg2"
	}
	comparison := ""
	if e.Op == "dynamic-includes" {
		comparison = " >= 0"
	}
	return fmt.Sprintf("return kir_dynamic_find<%t>(kir_dynamic_arg0, kir_dynamic_arg1, %s)%s; ", e.Op == "dynamic-last-index-of", start, comparison)
}

const cppDynamicCollectionPrelude = `
#include <algorithm>
#include <iterator>

template <typename T> static std::vector<T> kir_dynamic_reversed(const std::vector<T>& values) {
  auto result = values;
  std::reverse(result.begin(), result.end());
  return result;
}
template <typename T> static std::vector<T> kir_dynamic_slice(const std::vector<T>& values, std::int64_t start, std::int64_t end) {
  const auto first = kir_dynamic_offset(values.size(), start);
  const auto last = kir_dynamic_offset(values.size(), end);
  if (first >= last) return {};
  using Difference = typename std::vector<T>::difference_type;
  return std::vector<T>(values.begin() + static_cast<Difference>(first), values.begin() + static_cast<Difference>(last));
}
template <bool Reverse, typename T> static std::int64_t kir_dynamic_find(const std::vector<T>& values, const T& needle, std::int64_t start) noexcept {
  if constexpr (Reverse) {
    if (values.empty()) return -1;
    std::size_t remaining;
    if (start < 0) {
      const auto distance = std::uint64_t{0} - static_cast<std::uint64_t>(start);
      if (distance > values.size()) return -1;
      remaining = values.size() - static_cast<std::size_t>(distance) + 1;
    } else {
      const auto position = static_cast<std::uint64_t>(start);
      remaining = position >= values.size() ? values.size() : static_cast<std::size_t>(position) + 1;
    }
    using Difference = typename std::vector<T>::difference_type;
    const auto first = values.rend() - static_cast<Difference>(remaining);
    const auto found = std::find(first, values.rend(), needle);
    if (found != values.rend()) return static_cast<std::int64_t>(std::distance(found, values.rend()) - 1);
  } else {
    using Difference = typename std::vector<T>::difference_type;
    const auto first = values.begin() + static_cast<Difference>(kir_dynamic_offset(values.size(), start));
    const auto found = std::find(first, values.end(), needle);
    if (found != values.end()) return static_cast<std::int64_t>(std::distance(values.begin(), found));
  }
  return -1;
}

`
