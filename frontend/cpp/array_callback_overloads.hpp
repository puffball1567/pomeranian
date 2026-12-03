#pragma once
#include "overload_selection.hpp"

namespace source_frontend {
void select_array_callback_overload(Expression& value,
    const checking::Signatures& signatures, const CheckOverloadArgument& check);
void select_array_callback_candidates(Expression& value,
    const std::vector<std::string>& candidates, std::size_t captures,
    const checking::Signatures& signatures, const CheckOverloadArgument& check);
}
