// @koichiro
#include "text_transforms.hpp"
#include "records.hpp"
#include <stdexcept>

namespace source_frontend {
bool check_text_transform(Expression& value) {
  const auto& op = value.kind;
  const bool ascii_case = op == "string-lower-ascii" || op == "string-upper-ascii";
  const bool cut = op == "string-cut" || op == "string-cut-last";
  const bool strip = op == "string-strip-prefix" || op == "string-strip-suffix";
  if (!ascii_case && !cut && !strip) return false;
  if (value.arguments.size() != (ascii_case ? 1u : 2u) || !value.type_arguments.empty())
    throw std::runtime_error("text transform argument count/type arguments mismatch");
  for (const auto& argument : value.arguments)
    if (argument.type != "string") throw std::runtime_error("text transform requires string operands");
  value.type = cut ? record_type({{"found", "bool"}, {"before", "string"}, {"after", "string"}}) : "string";
  value.text.clear();
  return true;
}
}

// @spatial
// @initcheck
