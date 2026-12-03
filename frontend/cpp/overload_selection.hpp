#pragma once
#include "checking.hpp"
#include <functional>

namespace source_frontend {
using CheckOverloadArgument = std::function<void(Expression&, const std::string&)>;
// A method skips its already-checked receiver; an ordinary call checks all
// arguments. Both use exact types and the same default/ambiguity rules.
std::string select_exact_overload(Expression& call,
    const std::vector<std::string>& candidates, std::size_t first_argument,
    const checking::Signatures& signatures, const CheckOverloadArgument& check_argument,
    const std::string& diagnostic_name);
}
