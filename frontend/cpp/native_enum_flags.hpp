#pragma once
#include "syntax.hpp"
namespace source_frontend {
std::string native_enum_flag_builtin(const std::string& name);
bool native_enum_flag_operation(const std::string& kind);
void check_native_enum_flags(Expression& value);
}
