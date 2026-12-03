package kir

import "fmt"

func consoleReadAllValue(op string) Type {
	if op == "console-read-all-bytes" {
		return DynamicArrayType(TypeU8)
	}
	return TypeString
}

func consoleReadAllResult(op string) Type {
	return RecordType([]RecordField{
		{Name: "ok", Type: TypeBool},
		{Name: "tooLong", Type: TypeBool},
		{Name: "value", Type: consoleReadAllValue(op)},
	})
}

func validateConsoleReadAll(e Expression) error {
	if len(e.Arguments) != 1 || e.Arguments[0].Type != TypeI64 || e.Type != consoleReadAllResult(e.Op) {
		return fmt.Errorf("%s requires one int64 limit and the corresponding {ok, tooLong, value} result", e.Op)
	}
	return nil
}

const cppConsoleReadAllPrelude = `
template <typename R, typename Buffer>
static inline R kir_console_read_all(std::int64_t max_bytes) noexcept {
  Buffer content;
  if (!kir_console_fill_bytes(content, max_bytes)) return {};
  if (content.size() == static_cast<std::uint64_t>(max_bytes)) {
    // One extra byte distinguishes an exact fit from an overlong stream.
    if (std::fgetc(stdin) != EOF) return {false, true, {}};
    if (std::ferror(stdin) != 0) return {};
  }
  return {true, false, std::move(content)};
}
`
