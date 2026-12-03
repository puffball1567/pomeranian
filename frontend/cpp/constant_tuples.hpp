#pragma once
#include "syntax.hpp"
namespace source_frontend {
bool constant_tuple_operation(const std::string& kind);
Expression fold_tuple_constant(const Expression& value);
}
