#pragma once
#include "syntax.hpp"

namespace source_frontend {
bool constant_integer_alignment_kind(const std::string& kind);
Expression fold_integer_alignment_constant(const Expression& expression);
}
