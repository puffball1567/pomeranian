#pragma once
#include "overload_selection.hpp"

namespace source_frontend {
void lower_array_method_callback(Expression& value, const checking::Scope& scope,
    checking::Signatures& signatures, const CheckOverloadArgument& check);
}
