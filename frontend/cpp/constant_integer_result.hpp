#pragma once
#include "constant_integer.hpp"
#include "syntax.hpp"

namespace source_frontend::constant_integer {
inline Expression integer_literal(Bits bits, const std::string& type) {
  const auto text = type.front() == 'i'
      ? std::to_string(signed_value(bits, type)) : std::to_string(bits);
  return Expression{"literal", text, {}, type};
}
inline Expression boolean_literal(bool value) {
  return Expression{"boolean", value ? "true" : "false", {}, "bool"};
}
inline Expression checked_integer_result(const std::string& record, const std::string& value_type,
                                         bool ok, Bits bits = 0) {
  return Expression{"record-new", "", {boolean_literal(ok), integer_literal(ok ? bits : 0, value_type)},
      record, {"ok", "value"}};
}
}
