#pragma once
#include "syntax.hpp"
namespace source_frontend {
std::string owned_array_payload(const std::string& type);
std::string owned_array_builtin(const std::string& name);
void check_owned_array_access(Expression& value);
}
