#pragma once
#include "checking.hpp"
#include "function_types.hpp"

namespace source_frontend::checking {
bool has_inferred_arrow(const Expression& reference, const Signatures& signatures);
bool has_contextual_arrow_parameters(const Expression& reference, const Signatures& signatures);
void supply_arrow_context(const Expression& reference, const std::string& expected, Signatures& signatures);
void supply_arrow_context(const Expression& reference, const FunctionShape& shape, Signatures& signatures);
void supply_invoked_arrow_context(Expression& call, const std::string& expected, Signatures& signatures,
    const std::function<void(Expression&, const std::string&)>& check);
void supply_array_arrow_context(Expression& call, const std::string& expected, Signatures& signatures,
    const std::function<void(Expression&, const std::string&)>& check);
}
