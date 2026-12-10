#include <cerrno>
#include <cstdint>
#include <cstdio>
#include <cstring>

extern "C" std::int64_t ProbeRead() noexcept;
extern "C" std::int64_t ProbeWrite() noexcept;
static bool sent_bytes = false;

// @counted_by(buffer: size)
static ssize_t partial_read(void*, char* buffer, std::size_t size) noexcept {
  if (sent_bytes || size < 3) { errno = EIO; return -1; }
  const char bytes[] = {'\0', static_cast<char>(255), '\3'};
  std::memcpy(buffer, bytes, sizeof(bytes));
  sent_bytes = true;
  return sizeof(bytes);
}

static ssize_t partial_write(void*, const char*, std::size_t size) noexcept {
  errno = ENOSPC;
  return size < 2 ? 0 : 2;
}

int main() {
  cookie_io_functions_t input_ops{};
  input_ops.read = partial_read;
  auto* const input = fopencookie(nullptr, "r", input_ops);
  if (input == nullptr) return 10;
  auto* const saved_input = stdin;
  stdin = input;
  const auto read = ProbeRead();
  stdin = saved_input;
  if (std::fclose(input) != 0 || read != 0) return 11;

  cookie_io_functions_t output_ops{};
  output_ops.write = partial_write;
  auto* const output = fopencookie(nullptr, "w", output_ops);
  if (output == nullptr) return 12;
  if (std::setvbuf(output, nullptr, _IONBF, 0) != 0) {
    std::fclose(output);
    return 13;
  }
  auto* const saved_output = stdout;
  stdout = output;
  const auto written = ProbeWrite();
  stdout = saved_output;
  if (std::fclose(output) != 0 || written != 2) return 14;
  return std::puts("3 preserved bytes, 2 accepted bytes") < 0 ? 15 : 0;
}

// @koichiro
// @spatial
// @initcheck
