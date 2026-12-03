#pragma once
#include "syntax.hpp"

namespace source_frontend {
bool constant_checked_kind(const std::string& kind);
Expression fold_checked_constant(const Expression& expression);
}
