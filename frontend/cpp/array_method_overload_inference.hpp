#pragma once
#include "overload_selection.hpp"

namespace source_frontend {
// Select only from parameter evidence; result context never resolves a tie.
void select_inferred_array_method_overload(Expression& value,
    const std::vector<std::string>& candidates,
    const checking::Signatures& signatures, const CheckOverloadArgument& check);
}
