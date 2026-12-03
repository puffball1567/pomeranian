#pragma once
#include "syntax.hpp"

namespace source_frontend {
bool array_segment_operation(const std::string& kind);
std::string array_segment_context(const Expression& value, const std::string& expected);
void check_array_segments(Expression& value);
}
