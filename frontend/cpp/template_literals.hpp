#pragma once
#include "syntax.hpp"

namespace source_frontend {
struct TemplateText {
  std::string hex;
  bool interpolation = false;
};
TemplateText read_template_text(const std::string& source, std::size_t& position);
void lower_template_literal(Expression& expression);
}
