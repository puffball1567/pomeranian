// @koichiro
#include "namespace_data_tokens.hpp"
#include "type_aliases.hpp"
#include "terminators.hpp"
#include <stdexcept>

namespace source_frontend {
std::size_t namespace_data_end(const std::vector<Token>& tokens, std::size_t start) {
  if (start + 3 >= tokens.size()) throw std::runtime_error("incomplete namespace data declaration");
  if (tokens.at(start).text == "type") {
    if (tokens.at(start + 2).text != "=") throw std::runtime_error("namespace type requires an alias target");
    const auto end = alias_type_end(tokens, start + 3);
    if (end >= tokens.size() || (tokens.at(end).text != ";" && !implicit_terminator(tokens, end)))
      throw std::runtime_error("expected namespace type terminator");
    return end;
  }
  if (tokens.at(start + 2).text != ":") throw std::runtime_error("namespace constants require an explicit type");
  std::vector<std::string> closing;
  for (auto p = start + 3; p < tokens.size(); ++p) {
    const auto& text = tokens.at(p).text;
    const bool declaration = text == "function" || text == "const" || text == "type" || text == "namespace" || text == "export";
    if (closing.empty() && (text == ";" || text == "}" || text.empty() ||
        (declaration && implicit_terminator(tokens, p)))) return p;
    if (text == "(" || text == "[" || text == "{")
      closing.push_back(text == "(" ? ")" : text == "[" ? "]" : "}");
    else if (text == ")" || text == "]" || text == "}") {
      if (closing.empty() || closing.back() != text) throw std::runtime_error("unbalanced namespace constant");
      closing.pop_back();
    }
  }
  throw std::runtime_error("unclosed namespace constant");
}
}
// @spatial
// @initcheck
// @koichiro
