// @koichiro
// @spatial
// @initcheck
#include <iostream>

static bool observe(std::ostream& stream, const char* text, bool line) {
  stream << text;
  if (line) stream.put('\n');
  return static_cast<bool>(stream);
}

int main() {
  if (!observe(std::cout, "", false) || !observe(std::cout, "Hello, ", false) ||
      !observe(std::cout, "世界", true)) return 1;
  if (!observe(std::cout, "", true) || !observe(std::cout, "%s%n", false)) return 2;

  const char raw[] = {'A', '\0', static_cast<char>(255), 'B', '\n'};
  std::cout.write(raw, sizeof(raw));
  if (!std::cout) return 3;
  if (!observe(std::cerr, "warning", true) || !observe(std::cerr, "error", true)) return 4;
  const int left = observe(std::cout, "first", true) ? 4 : 0;
  const int right = observe(std::cout, "second", true) ? 2 : 0;
  std::cout << left * 10 + right << '\n';
}

// @koichiro
// @spatial
// @initcheck
