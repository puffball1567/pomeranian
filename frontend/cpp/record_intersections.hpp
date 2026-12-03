#pragma once
#include "syntax.hpp"

namespace source_frontend {
// Merge exact copyable structural fields; conflicting contracts are errors.
std::string intersect_record_types(const std::string& left, const std::string& right);
}
