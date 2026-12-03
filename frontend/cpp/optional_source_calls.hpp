#pragma once
#include "overload_selection.hpp"

namespace source_frontend::checking {
bool lower_optional_source_call(Expression& expression, const Scope& scope,
    Signatures& signatures, const CheckOverloadArgument& check_expression);
}
