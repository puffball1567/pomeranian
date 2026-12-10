// @koichiro
#include "text_utf8.hpp"
#include "arrays.hpp"
#include "dynamic_arrays.hpp"
#include "records.hpp"
#include <stdexcept>

namespace source_frontend {
bool check_text_utf8(Expression& value) {
  const bool at = value.kind == "string-utf8-at";
  const bool slice = value.kind == "string-utf8-slice";
  const bool search = value.kind == "string-utf8-index-of" || value.kind == "string-utf8-last-index-of";
  const bool split_n = value.kind == "string-utf8-split-n";
  const bool split = split_n || value.kind == "string-utf8-split";
  const bool replace = value.kind == "string-utf8-replace" || value.kind == "string-utf8-replace-all";
  if (!at && !slice && !search && !split && !replace && value.kind != "string-utf8-valid" && value.kind != "string-utf8-count" &&
      value.kind != "string-utf8-decode" && value.kind != "string-utf8-encode") return false;
  const std::size_t arity = (slice || split_n || replace) ? 3 : (at || search || split) ? 2 : 1;
  if (value.arguments.size() != arity || !value.type_arguments.empty())
    throw std::runtime_error("invalid UTF-8 operand count or type arguments");
  for (std::size_t i = 1; i < arity; ++i) {
    const bool text_operand = replace || (i == 1 && (search || split));
    if (value.arguments.at(i).type != (text_operand ? "string" : "i64"))
      throw std::runtime_error(text_operand ? "UTF-8 needle, separator or replacement must be a byte string" :
          "UTF-8 positions and split limits require int64");
  }
  const auto& input = value.arguments.front().type;
  if (value.kind == "string-utf8-encode") {
    if (array_element(input) != "u32" && dynamic_array_element(input) != "u32")
      throw std::runtime_error("encodeUtf8 requires a fixed or owning uint32 code point array");
    value.type = record_type({{"ok", "bool"}, {"value", "string"}});
  } else if (replace) {
    if (input != "string") throw std::runtime_error("UTF-8 replacement requires a byte string receiver");
    value.type = record_type({{"ok", "bool"}, {"value", "string"}});
  } else if (split) {
    if (input != "string") throw std::runtime_error("UTF-8 splitting requires a byte string receiver");
    value.type = record_type({{"ok", "bool"}, {"value", dynamic_array_type("string")}});
  } else if (search) {
    if (input != "string") throw std::runtime_error("UTF-8 search requires a byte string receiver");
    value.type = record_type({{"ok", "bool"}, {"value", "i64"}});
  } else if (at || slice) {
    if (input != "string") throw std::runtime_error("UTF-8 code point access requires a byte string");
    value.type = record_type({{"ok", "bool"}, {"value", at ? "u32" : "string"}});
  } else {
    if (input != "string") throw std::runtime_error("UTF-8 decoding and validation require a byte string");
    value.type = value.kind == "string-utf8-valid" ? "bool" :
        record_type({{"ok", "bool"}, {"value", value.kind == "string-utf8-count" ? "i64" : dynamic_array_type("u32")}});
  }
  value.text.clear();
  return true;
}
}

// @spatial
// @initcheck
