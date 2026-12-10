#include "class_generic_methods.hpp"
#include "class_static_methods.hpp"
#include <stdexcept>

namespace source_frontend {
std::vector<Token> parse_class_method_generics(const std::vector<Token>& tokens,
    std::size_t& position) {
  if (position >= tokens.size() || tokens.at(position).text != "<") return {};
  const auto start = position;
  unsigned angles = 0;
  std::vector<std::string> closing;
  for (; position < tokens.size(); ++position) {
    const auto& text = tokens.at(position).text;
    if (text.empty()) break;
    if (text == "(" || text == "[" || text == "{") {
      closing.push_back(text == "(" ? ")" : text == "[" ? "]" : "}");
    } else if (text == ")" || text == "]" || text == "}") {
      if (closing.empty() || closing.back() != text)
        throw std::runtime_error("unbalanced generic method declaration");
      closing.pop_back();
    } else if (closing.empty() && text == "<") ++angles;
    else if (closing.empty() && text == ">" && --angles == 0) {
      ++position;
      return {tokens.begin() + start, tokens.begin() + position};
    }
  }
  throw std::runtime_error("unterminated generic method declaration");
}
bool supports_static_method_generics(const Function& function) {
  return function.class_member && class_static_target_name(function.name) &&
      !function.class_getter && !function.class_setter && !function.class_static_getter && !function.value_method;
}
bool supports_instance_method_generics(const Function& function) {
  return function.class_member &&
      (function.value_method || function.name.rfind("$class_method_", 0) == 0) &&
      !function.class_getter && !function.class_setter && !function.class_static_getter;
}
}

// @koichiro file-wide ownership checking; no declaration follows this marker.

// @spatial
// @initcheck
