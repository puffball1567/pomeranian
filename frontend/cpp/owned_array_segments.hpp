#pragma once
#include "syntax.hpp"

namespace source_frontend {
bool owned_array_segment_operation(const std::string& kind);
void check_owned_array_segment(Expression& value);
}
