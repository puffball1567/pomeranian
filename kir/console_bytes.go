package kir

import "fmt"

func consoleReadBytesResult() Type {
	return RecordType([]RecordField{
		{Name: "eof", Type: TypeBool},
		{Name: "ok", Type: TypeBool},
		{Name: "value", Type: DynamicArrayType(TypeU8)},
	})
}

func consoleWriteBytesResult() Type {
	return RecordType([]RecordField{
		{Name: "ok", Type: TypeBool},
		{Name: "written", Type: TypeI64},
	})
}

func validateConsoleBytes(e Expression) error {
	if e.Op == "console-read-bytes" {
		if len(e.Arguments) != 1 || e.Arguments[0].Type != TypeI64 || e.Type != consoleReadBytesResult() {
			return fmt.Errorf("readBytes requires one int64 limit and an {eof, ok, value: Array<uint8>} result")
		}
		return nil
	}
	if len(e.Arguments) != 2 || e.Arguments[0].Type != DynamicArrayType(TypeU8) ||
		e.Arguments[1].Type != TypeBool || e.Type != consoleWriteBytesResult() {
		return fmt.Errorf("binary console output requires Array<uint8>, a boolean stream selector, and an {ok, written: int64} result")
	}
	return nil
}

const cppConsoleFillBytesPrelude = `
#include <new>
#include <span>

template <typename Buffer>
static inline bool kir_console_fill_bytes(Buffer& bytes, std::int64_t max_bytes) noexcept {
  if (max_bytes < 0 || static_cast<std::uint64_t>(max_bytes) > bytes.max_size()) return false;
  const auto limit = static_cast<std::size_t>(max_bytes);
  constexpr std::size_t block_size = 4096;
  while (bytes.size() < limit) {
    const auto offset = bytes.size();
    const auto remaining = limit - offset;
    const auto count = remaining < block_size ? remaining : block_size;
    // Make each writable range available before consuming its input.
    try {
      bytes.resize(offset + count);
    } catch (const std::bad_alloc&) {
      return false;
    }
    const auto target = std::span<typename Buffer::value_type>(bytes).subspan(offset, count);
    const auto received = std::fread(target.data(), 1, target.size(), stdin);
    if (received == count) continue;
    bytes.resize(offset + received);
    return std::ferror(stdin) == 0;
  }
  return true;
}
`

const cppConsoleReadBytesPrelude = `
template <typename R>
static inline R kir_console_read_bytes(std::int64_t max_bytes) noexcept {
  std::vector<std::uint8_t> bytes;
  if (!kir_console_fill_bytes(bytes, max_bytes)) return {false, false, std::move(bytes)};
  if (bytes.empty() && max_bytes > 0) return {true, false, {}};
  return {false, true, std::move(bytes)};
}
`

const cppConsoleWriteBytesPrelude = `
template <typename R>
static inline R kir_console_write_bytes(const std::vector<std::uint8_t>& bytes, bool diagnostic) noexcept {
  if (bytes.size() > static_cast<std::uint64_t>(INT64_MAX)) return {};
  if (bytes.empty()) return {true, 0};
  auto* const stream = diagnostic ? stderr : stdout;
  const auto written = std::fwrite(bytes.data(), 1, bytes.size(), stream);
  return {written == bytes.size(), static_cast<std::int64_t>(written)};
}
`
