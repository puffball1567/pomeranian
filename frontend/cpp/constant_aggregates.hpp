#pragma once
#include "syntax.hpp"
#include <functional>

namespace source_frontend {
bool constant_aggregate_builtin(const std::string& name);
bool constant_aggregate_operation(const Expression& expression);
Expression fold_aggregate_constant(const Expression& expression);
Expression build_positional_constant(const std::string& type, bool record,
    const std::vector<std::reference_wrapper<const Expression>>& items);
}
