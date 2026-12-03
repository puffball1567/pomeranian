#include <chrono>
#include <cstdlib>
#include <iostream>
#include <string>

int main(int argc, char** argv) {
  if (argc != 5) return 1;
  const std::int64_t n = std::strtoll(argv[2], nullptr, 10);
  const std::uint64_t seed = std::strtoull(argv[3], nullptr, 10);
  const std::size_t length = std::strtoull(argv[4], nullptr, 10);
  std::string text(length, 'a');
  for (std::size_t i = 0; i < length; ++i) text[i] = static_cast<char>('a' + i % 26);
  const bool integer = std::string(argv[1]) == "integer";
  const auto start = std::chrono::steady_clock::now();
  const auto result = integer ? PROBE_INTEGER(n, seed) : PROBE_TEXT(n, seed, text);
  const auto elapsed = std::chrono::duration_cast<std::chrono::nanoseconds>(std::chrono::steady_clock::now() - start).count();
  std::cout << result << ' ' << elapsed << '\n';
}
