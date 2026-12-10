// @koichiro
#include <cstddef>
#include <cstdio>
#include <iostream>
#include <string>
#include <utility>

struct Input {
  bool ok;
  bool too_long;
  std::string content;
};

Input read_all(int limit) {
  if (limit < 0) return {};
  std::string result;
  for (int ch = std::cin.get(); ch != EOF; ch = std::cin.get()) {
    if (result.size() == static_cast<std::size_t>(limit)) return {false, true, {}};
    result.push_back(static_cast<char>(ch));
  }
  if (std::cin.bad() || std::ferror(stdin) != 0 || !std::cin.eof()) return {};
  return {true, false, std::move(result)};
}

int main() {
  const int mode = std::cin.get();
  const int first = std::cin.get();
  const int size = first == EOF ? 0 : first;
  const int limit = mode != 'T' && mode != 'B' ? 1048576 : size == 254 ? -1 : size == 255 ? 4097 : size;
  const auto content = read_all(limit);
  std::cout << content.ok << content.too_long << ' ' << content.content.size() << '\n' << content.content;
  const int next = std::cin.get();
  const bool eof = next == EOF && std::cin.eof() && !std::cin.bad() && std::ferror(stdin) == 0;
  std::cout << (next != EOF) << eof
            << ' ' << (next == EOF ? 0 : next) << '\n';
}

// @spatial
// @initcheck
