#pragma once
#include "syntax.hpp"

namespace source_frontend {
// Fold a checked, pure integer expression and normalize its KIR bound to i64.
Expression constant_shape_value(const Expression& value);
unsigned constant_bound(Expression& value, unsigned minimum, unsigned maximum);
}
