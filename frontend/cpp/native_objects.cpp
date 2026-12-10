// @koichiro
#include "native_objects.hpp"
#include "function_types.hpp"
#include <stdexcept>

namespace source_frontend {
bool native_object_type(const std::string& type) { return type.rfind("cpp-owned:", 0) == 0; }
std::string native_object_type(const std::string& header, const std::string& symbol) {
  const auto letter = [](char c) { return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_'; };
  const auto digit = [](char c) { return c >= '0' && c <= '9'; };
  std::size_t start = 0;
  do {
    const auto end = header.find('/', start);
    const auto part = header.substr(start, end == std::string::npos ? end : end - start);
    if (part.empty() || part == "." || part == "..") throw std::runtime_error("CppObject requires a relative header name");
    for (char c : part) if (!letter(c) && !digit(c) && c != '-' && c != '.') throw std::runtime_error("invalid CppObject header");
    if (end == std::string::npos) break;
    start = end + 1;
  } while (true);
  start = 0;
  do {
    const auto end = symbol.find("::", start);
    const auto part = symbol.substr(start, end == std::string::npos ? end : end - start);
    if (part.empty() || !letter(part.front())) throw std::runtime_error("CppObject requires a qualified C++ identifier");
    for (char c : part) if (!letter(c) && !digit(c)) throw std::runtime_error("invalid CppObject symbol");
    if (end == std::string::npos) break;
    start = end + 2;
  } while (true);
  return "cpp-owned:{\"header\":" + json_string(header) + ",\"symbol\":" + json_string(symbol) + "}";
}
}

// @spatial
// @initcheck
