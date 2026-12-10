// @koichiro
#include "integer_safe.hpp"
#include "scalar_types.hpp"
#include "records.hpp"
#include <map>
#include <stdexcept>

namespace source_frontend {
std::string integer_safe_operation(const std::string& name) {
  static const std::map<std::string, std::string> operations = {
    {"tryDiv", "integer-try-div"}, {"tryRem", "integer-try-rem"},
    {"tryNeg", "integer-try-neg"}, {"tryAbs", "integer-try-abs"},
    {"saturatingNeg", "integer-saturating-neg"}, {"saturatingAbs", "integer-saturating-abs"}
  };
  const auto found = operations.find(name);
  return found == operations.end() ? "" : found->second;
}
void check_integer_safe(Expression& value) {
  const bool binary = value.kind == "integer-try-div" || value.kind == "integer-try-rem";
  const bool unary = value.kind == "integer-try-neg" || value.kind == "integer-try-abs";
  const bool saturating = value.kind == "integer-saturating-neg" || value.kind == "integer-saturating-abs";
  if ((!binary && !unary && !saturating) || value.arguments.size() != (binary ? 2u : 1u) || !value.type_arguments.empty())
    throw std::runtime_error("safe integer operation argument count/type arguments mismatch");
  const auto& type = value.arguments.front().type;
  if (!integer_type(type) || (binary && value.arguments.at(1).type != type))
    throw std::runtime_error("safe integer operation requires matching fixed-width integers or integer constraints");
  value.type = saturating ? type : record_type({{"ok", "bool"}, {"value", type}});
  value.text.clear();
}
}

// @spatial
// @initcheck
