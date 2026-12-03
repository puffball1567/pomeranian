package kir

import "fmt"

func isTextHex(op string) bool { return op == "string-hex-encode" || op == "string-hex-decode" }

func moduleUsesTextHex(m Module) bool {
	found := false
	for _, f := range m.Functions {
		walkStatementExpressions(f.Body, func(e Expression) { found = found || isTextHex(e.Op) })
	}
	return found
}

func validateTextHex(e Expression) error {
	if !isTextHex(e.Op) || len(e.Arguments) != 1 || e.Arguments[0].Type != TypeString || e.Type != checkedByteStringResultType() ||
		e.Name != "" || e.Target != "" || e.Value != "" || e.Operator != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("hex conversion requires one byte string, checked string result and no unrelated metadata")
	}
	return nil
}

func emitCPPTextHex(e Expression, args []string) string {
	return cppTextOperandPrefix(e, args) + fmt.Sprintf("return kir_text_hex<%s, %t>(kir_text_0); }())", cppType(e.Type), e.Op == "string-hex-decode")
}

const cppTextHexPrelude = `
[[maybe_unused]] static inline int kir_text_hex_digit(unsigned char c) noexcept {
  if (c >= '0' && c <= '9') return c - '0';
  if (c >= 'a' && c <= 'f') return c - 'a' + 10;
  if (c >= 'A' && c <= 'F') return c - 'A' + 10;
  return -1;
}
template <typename R, bool Decode> static inline R kir_text_hex(const std::string& text) noexcept {
  R result{};
  if constexpr (Decode) {
    if (text.size() % 2 != 0) return result;
    // Validate the whole input before allocating or exposing decoded bytes.
    for (unsigned char c : text) if (kir_text_hex_digit(c) < 0) return result;
    result.F1.reserve(text.size() / 2);
    int high = -1;
    for (unsigned char c : text) {
      const auto digit = kir_text_hex_digit(c);
      if (high < 0) high = digit;
      else {
        result.F1.push_back(static_cast<char>(high * 16 + digit));
        high = -1;
      }
    }
  } else {
    if (text.size() > static_cast<std::uint64_t>(std::numeric_limits<std::int64_t>::max()) / 2 ||
        text.size() > result.F1.max_size() / 2) return result;
    constexpr char digits[] = "0123456789abcdef";
    result.F1.reserve(text.size() * 2);
    for (unsigned char byte : text) {
      result.F1.push_back(digits[(byte >> 4) & 15]);
      result.F1.push_back(digits[byte & 15]);
    }
  }
  result.F0 = true;
  return result;
}
`
