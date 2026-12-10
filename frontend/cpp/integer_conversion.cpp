// @koichiro
#include "integer_conversion.hpp"
#include "records.hpp"
#include "scalar_types.hpp"
#include <stdexcept>

namespace source_frontend {
void check_integer_conversion(Expression& value) {
  const bool checked = value.kind == "integer-convert-checked";
  if ((!checked && value.kind != "integer-convert-saturating") || value.arguments.size() != 1 ||
      !value.type_arguments.empty() || !integer_type(value.type) || !integer_type(value.arguments.front().type))
    throw std::runtime_error("checked/saturating integer conversion requires integer source and target constraints");
  if (checked) value.type = record_type({{"ok", "bool"}, {"value", value.type}});
  value.text.clear();
}
}

// @spatial
// @initcheck
