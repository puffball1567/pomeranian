#pragma once
#include "overload_selection.hpp"

namespace source_frontend::checking {
// Share ordinary-call inference/default selection, then validate the selected
// adapter as a function value before discarding the optional call's result.
bool lower_optional_generic_call(Expression& expression, const Scope& scope,
    Signatures& signatures, const CheckOverloadArgument& check_expression);
}
