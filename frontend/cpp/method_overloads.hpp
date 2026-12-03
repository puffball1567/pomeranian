#pragma once
#include "checking.hpp"
#include <functional>

namespace source_frontend {
// Exact source types choose a private target. C++ implicit conversions and
// return-type-based overload ranking are not part of this source-level rule.
std::vector<std::string> value_method_candidates(const std::string& name,
    const std::string& receiver_type, const checking::Scope& scope,
    const checking::Signatures& signatures, const std::string& extension_lookup = "");
std::string select_value_method_call(Expression& call,
    const checking::Scope& scope, const checking::Signatures& signatures,
    const std::function<void(Expression&, const std::string&)>& check_argument);
std::string select_bound_value_method(const std::string& name,
    const std::string& receiver_type, const std::string& annotation,
    const checking::Scope& scope, const checking::Signatures& signatures,
    const std::string& extension_lookup = "");
}
