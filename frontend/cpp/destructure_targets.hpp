#pragma once
#include "syntax.hpp"

namespace source_frontend {
Statement lower_destructure_target(const Expression& target, Expression value);
}
