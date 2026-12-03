#pragma once
#include "syntax.hpp"
namespace source_frontend {
bool owned_array_storage_operation(const std::string& op);
void check_owned_array_storage(Expression& value);
}
