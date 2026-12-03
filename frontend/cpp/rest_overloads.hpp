#pragma once
#include "overload_selection.hpp"

namespace source_frontend {
std::string select_rest_overload(Expression& call, const std::vector<std::string>& candidates,
    const checking::Signatures& signatures, const CheckOverloadArgument& check_argument);
}
