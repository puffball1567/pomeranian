package kir

import "fmt"

func consoleByteResult() Type {
	return RecordType([]RecordField{
		{Name: "eof", Type: TypeBool},
		{Name: "ok", Type: TypeBool},
		{Name: "value", Type: TypeU8},
	})
}

func consoleLineResult() Type {
	return RecordType([]RecordField{
		{Name: "eof", Type: TypeBool},
		{Name: "ok", Type: TypeBool},
		{Name: "tooLong", Type: TypeBool},
		{Name: "value", Type: TypeString},
	})
}

func validateConsoleInput(e Expression) error {
	if e.Op == "console-read-byte" {
		if len(e.Arguments) != 0 || e.Type != consoleByteResult() {
			return fmt.Errorf("readByte requires no operands and an {eof, ok, value: uint8} result")
		}
		return nil
	}
	if len(e.Arguments) != 1 || e.Arguments[0].Type != TypeI64 || e.Type != consoleLineResult() {
		return fmt.Errorf("readLine requires one int64 limit and an {eof, ok, tooLong, value: string} result")
	}
	return nil
}

const cppConsoleReadBytePrelude = `
template <typename R>
static inline R kir_console_read_byte() noexcept {
  const int byte = std::fgetc(stdin);
  if (byte != EOF) return {false, true, static_cast<std::uint8_t>(byte)};
  return {std::ferror(stdin) == 0, false, 0};
}
`

const cppConsoleReadLinePrelude = `
#include <new>

template <typename R>
static inline R kir_console_read_line(std::int64_t max_bytes) noexcept {
  std::string line;
  if (max_bytes < 0 || static_cast<std::uint64_t>(max_bytes) > line.max_size()) return {};
  const auto limit = static_cast<std::size_t>(max_bytes);
  bool too_long = false;
  bool allocation_failed = false;
  int byte = std::fgetc(stdin);
  for (; byte != EOF && byte != '\n'; byte = std::fgetc(stdin)) {
    // After an overflow or exhausted allocation, discard the tail of this line.
    if (too_long || allocation_failed) continue;
    if (line.size() == limit) {
      too_long = true;
      continue;
    }
    try {
      line.push_back(static_cast<char>(byte));
    } catch (const std::bad_alloc&) {
      allocation_failed = true;
    }
  }
  if (allocation_failed || (byte == EOF && std::ferror(stdin) != 0)) return {};
  if (too_long) return {false, false, true, {}};
  if (byte == EOF && line.empty()) return {true, false, false, {}};
  return {false, true, false, std::move(line)};
}
`
