// @koichiro
#include "integer_alignment.hpp"
#include "scalar_types.hpp"
#include "native_enums.hpp"
#include "records.hpp"
#include <stdexcept>

namespace source_frontend {
std::string integer_alignment_operation(const std::string& name) {
  if (name == "tryBitCeil") return "integer-bit-ceil-checked";
  if (name == "tryAlignUp") return "integer-align-up";
  if (name == "tryAlignDown") return "integer-align-down";
  if (name == "isAligned") return "integer-is-aligned";
  return "";
}
void check_integer_alignment(Expression& value) {
  const bool ceil = value.kind == "integer-bit-ceil-checked";
  const bool query = value.kind == "integer-is-aligned";
  if ((!ceil && !query && value.kind != "integer-align-up" && value.kind != "integer-align-down") ||
      value.arguments.size() != (ceil ? 1u : 2u) || !value.type_arguments.empty())
    throw std::runtime_error("checked bit ceiling/alignment argument count or type arguments mismatch");
  const auto& type = value.arguments.front().type;
  if ((!unsigned_integer_type(type) && !(ceil && native_enum_type(type))) || (!ceil && value.arguments.at(1).type != type))
    throw std::runtime_error("alignment requires matching unsigned fixed-width integers or unsignedInteger constraints");
  value.type = query ? "bool" : record_type({{"ok", "bool"}, {"value", type}});
  value.text.clear();
}
}

// @spatial
// @initcheck
