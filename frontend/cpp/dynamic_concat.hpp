#pragma once
#include "syntax.hpp"

namespace source_frontend {
bool lower_dynamic_concat(Expression& value);
void check_dynamic_concat(Expression& value);
}
