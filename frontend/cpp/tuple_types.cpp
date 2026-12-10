// @koichiro
#include "tuple_types.hpp"
#include "records.hpp"
#include "constant_bounds.hpp"
#include <charconv>
#include <stdexcept>

namespace source_frontend {
bool tuple_type_ahead(const std::vector<Token>& tokens, std::size_t position) {
  if (position >= tokens.size() || tokens.at(position).text != "[") return false;
  if (position + 1 < tokens.size() && tokens.at(position + 1).text == "]") return true;
  unsigned square = 0, round = 0, brace = 0, angle = 0;
  bool comma = false;
  for (std::size_t i = position; i < tokens.size(); ++i) {
    const auto& token = tokens.at(i).text;
    if (token == "[") ++square;
    else if (token == "]") { if (--square == 0) return comma; }
    else if (token == "(") ++round;
    else if (token == ")" && round) --round;
    else if (token == "{") ++brace;
    else if (token == "}" && brace) --brace;
    else if (token == "<") ++angle;
    else if (token == ">" && angle) --angle;
    else if (token == "," && square == 1 && round == 0 && brace == 0 && angle == 0) comma = true;
  }
  return false;
}

std::string tuple_index_field(const std::string& type, const Expression& expression) {
  const auto index = constant_shape_value(expression);
  if (index.kind != "literal" && index.kind != "typed-constant") throw std::runtime_error("tuple index must be a constant position");
  std::size_t position = 0;
  const auto parsed = std::from_chars(index.text.data(), index.text.data() + index.text.size(), position);
  if (parsed.ec != std::errc{} || parsed.ptr != index.text.data() + index.text.size())
    throw std::runtime_error("tuple index must be a non-negative constant position");
  return positional_tuple_field(type, position);
}

std::string tuple_field_name(std::size_t index) {
  return std::string("item_") + (index < 10 ? "0" : "") + std::to_string(index);
}
}

// @koichiro file-wide ownership checking; no declaration follows this marker.

// @spatial
// @initcheck
