// @koichiro
#include "text_processing.hpp"
#include "arrays.hpp"
#include "dynamic_arrays.hpp"
#include <stdexcept>

namespace source_frontend {
bool check_text_processing(Expression& value) {
  const auto& op = value.kind;
  const bool trim = op == "string-trim-ascii" || op == "string-trim-ascii-start" || op == "string-trim-ascii-end";
  const bool split = op == "string-split" || op == "string-split-n";
  const bool join = op == "string-join";
  if (!trim && !split && !join) return false;
  const auto arity = trim ? 1u : op == "string-split-n" ? 3u : 2u;
  if (value.arguments.size() != arity || !value.type_arguments.empty())
    throw std::runtime_error("text method argument count/type arguments mismatch");
  const auto& input = value.arguments.at(0).type;
  if (join) {
    if (array_element(input) != "string" && dynamic_array_element(input) != "string")
      throw std::runtime_error("join requires a fixed or owning string array");
  } else if (input != "string") throw std::runtime_error("text method requires a string receiver");
  if (!trim && value.arguments.at(1).type != "string")
    throw std::runtime_error("text separator must be a string");
  if (op == "string-split-n" && value.arguments.at(2).type != "i64")
    throw std::runtime_error("splitN limit must be int64");
  value.type = split ? dynamic_array_type("string") : "string";
  value.text.clear();
  return true;
}
}

// @spatial
// @initcheck
