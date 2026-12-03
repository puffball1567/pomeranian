#pragma once
#include "overload_selection.hpp"

namespace source_frontend {
// Resolve only statically known non-null callees. Nullable/runtime function
// values and getter-produced callables retain ordinary optional-call checking.
bool lower_optional_known_call(Expression& expression, const checking::Scope& scope,
    const checking::Signatures& signatures, const CheckOverloadArgument& check_argument);
}
