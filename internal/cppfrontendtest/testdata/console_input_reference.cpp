#include <cstdio>
#include <cstdint>
#include <iomanip>
#include <iostream>
#include <string>

struct Byte {
  bool ok;
  bool eof;
  unsigned value;
};

struct Line {
  bool ok;
  bool eof;
  bool too_long;
  std::string value;
};

static bool input_error() {
  return std::cin.bad() || std::ferror(stdin) != 0;
}

static Byte read_byte() {
  const int c = std::cin.get();
  if (c != std::char_traits<char>::eof()) return {true, false, static_cast<unsigned>(c)};
  return {false, !input_error(), 0};
}

static Line read_line(std::int64_t max_bytes = 4096) {
  if (max_bytes < 0) return {};
  std::string line;
  if (!std::getline(std::cin, line)) return {false, !input_error(), false, {}};
  if (line.size() > static_cast<std::uint64_t>(max_bytes)) return {false, false, true, {}};
  return {true, false, false, line};
}

static void show_byte(Byte value) {
  std::cout << value.ok << value.eof << ' ' << value.value << '\n';
}

static void show_line(const Line& value) {
  std::cout << value.ok << value.eof << value.too_long << ' ';
  for (unsigned char byte : value.value) {
    std::cout << std::hex << std::setw(2) << std::setfill('0') << static_cast<unsigned>(byte) << std::dec;
  }
  std::cout << '\n';
}

int main() {
  show_line(read_line(-1));
  const auto first = read_byte();
  const auto second = read_byte();
  show_byte(first);
  show_byte(second);
  show_byte(read_byte());
  show_line(read_line(0));
  show_line(read_line(3));
  show_line(read_line(2));
  show_line(read_line());
  show_line(read_line(64));
  show_line(read_line());
  show_line(read_line(0));
  show_byte(read_byte());
}

// @koichiro
// @spatial
// @initcheck
