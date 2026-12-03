#pragma once
#include "checking.hpp"
#include <functional>

namespace source_frontend {
// Reserved method identities cannot be supplied by the source lexer.
std::string class_operator_name(const std::string& operation);
void validate_class_operators(const std::vector<Function>& functions);
// The first operand is already checked; each remaining operand is checked
// through ordinary method overload selection and emitted exactly once.
bool lower_class_operator(Expression& expression, const checking::Scope& scope,
    const checking::Signatures& signatures,
    const std::function<void(Expression&, const std::string&)>& check_argument);
}
