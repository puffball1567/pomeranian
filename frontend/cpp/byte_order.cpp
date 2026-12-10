// @koichiro
#include "byte_order.hpp"
#include "arrays.hpp"
#include "layout_queries.hpp"
#include "scalar_types.hpp"
#include <stdexcept>

namespace source_frontend {
void check_byte_order(Expression& expr) {
  if (expr.arguments.size() != 1) throw std::runtime_error("byte conversion requires one operand");
  const auto& source = expr.arguments.at(0).type;
  if (expr.kind == "bytes-encode-le" || expr.kind == "bytes-encode-be") {
    if (!integer_type(source)) throw std::runtime_error("byte encoding requires an integer");
    expr.type = array_type(std::to_string(bit_cast_width(source)), "u8");
  } else {
    if (!integer_type(expr.text) || array_element(source) != "u8" || bit_cast_width(source) != bit_cast_width(expr.text))
      throw std::runtime_error("byte decoding requires a matching fixed uint8 array and integer target");
    expr.type = expr.text;
  }
  expr.text.clear();
}
}

// @spatial
// @initcheck
