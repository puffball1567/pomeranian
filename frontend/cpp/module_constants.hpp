#pragma once
#include "checking.hpp"

namespace source_frontend {
std::vector<std::string> module_constant_order(const checking::Signatures& signatures);
Expression fold_module_constant(const Expression& expression);
std::vector<std::string> module_constant_dependencies(const Expression& expression, const checking::Signatures& signatures);
Expression check_module_constant_value(const Function& declaration, checking::Signatures& signatures);
std::string check_constant_extent_value(Expression value, checking::Signatures& signatures);
std::string check_constant_alignment_value(Expression value, checking::Signatures& signatures);
}
