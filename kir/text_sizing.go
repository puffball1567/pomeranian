package kir

import "fmt"

func isTextSizing(op string) bool {
	switch op {
	case "string-repeat-bytes", "string-pad-start-bytes", "string-pad-end-bytes":
		return true
	}
	return false
}

func moduleUsesTextSizing(m Module) bool {
	used := false
	for _, f := range m.Functions {
		walkStatementExpressions(f.Body, func(e Expression) { used = used || isTextSizing(e.Op) })
	}
	return used
}

func validateTextSizing(e Expression) error {
	arity := 4
	if e.Op == "string-repeat-bytes" {
		arity = 3
	}
	if !isTextSizing(e.Op) || len(e.Arguments) != arity || e.Type != checkedByteStringResultType() ||
		e.Name != "" || e.Target != "" || e.Value != "" || e.Operator != "" || e.Intrinsic != "" ||
		len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("byte sizing requires a checked string result and matching operands")
	}
	if e.Arguments[0].Type != TypeString || (arity == 4 && e.Arguments[2].Type != TypeString) {
		return fmt.Errorf("byte sizing input and padding pattern must be strings")
	}
	if e.Arguments[1].Type != TypeI64 || e.Arguments[arity-1].Type != TypeI64 {
		return fmt.Errorf("byte sizing counts, widths and limits must be int64")
	}
	return nil
}

func emitCPPTextSizing(e Expression, args []string) string {
	prefix := cppTextOperandPrefix(e, args)
	if e.Op == "string-repeat-bytes" {
		return prefix + fmt.Sprintf("return kir_text_repeat_bytes<%s>(kir_text_0, kir_text_1, kir_text_2); }())", cppType(e.Type))
	}
	return prefix + fmt.Sprintf("return kir_text_pad_bytes<%s, %t>(kir_text_0, kir_text_1, kir_text_2, kir_text_3); }())",
		cppType(e.Type), e.Op == "string-pad-start-bytes")
}

const cppTextSizingPrelude = `
static inline void kir_text_append_pattern(std::string& output, const std::string& pattern,
                                           std::size_t bytes) noexcept {
  if (bytes == 0 || pattern.empty()) return;
  if (pattern.size() == 1) {
    output.append(bytes, pattern.front());
    return;
  }
  while (bytes >= pattern.size()) {
    output.append(pattern);
    bytes -= pattern.size();
  }
  if (bytes != 0) output.append(pattern, 0, bytes);
}

template <typename R>
static inline R kir_text_repeat_bytes(const std::string& input, std::int64_t count,
                                      std::int64_t max_bytes) noexcept {
  R result{};
  if (count < 0 || max_bytes < 0) return result;
  if (!input.empty() && count != 0) {
    const auto copies = static_cast<std::uint64_t>(count);
    if (copies > static_cast<std::uint64_t>(max_bytes) / input.size() ||
        copies > result.F1.max_size() / input.size()) return result;
    const auto size = input.size() * static_cast<std::size_t>(copies);
    result.F1.reserve(size);
    kir_text_append_pattern(result.F1, input, size);
  }
  result.F0 = true;
  return result;
}

template <typename R, bool Left>
static inline R kir_text_pad_bytes(const std::string& input, std::int64_t width,
                                   const std::string& pattern, std::int64_t max_bytes) noexcept {
  R result{};
  if (width < 0 || max_bytes < 0) return result;
  const auto requested = static_cast<std::uint64_t>(width);
  const auto size = requested < input.size() ? static_cast<std::uint64_t>(input.size()) : requested;
  if (size > static_cast<std::uint64_t>(max_bytes) || size > result.F1.max_size()) return result;
  const auto padding = static_cast<std::size_t>(size) - input.size();
  if (padding != 0 && pattern.empty()) return result;
  result.F1.reserve(static_cast<std::size_t>(size));
  if constexpr (Left) kir_text_append_pattern(result.F1, pattern, padding);
  result.F1.append(input);
  if constexpr (!Left) kir_text_append_pattern(result.F1, pattern, padding);
  result.F0 = true;
  return result;
}
`
