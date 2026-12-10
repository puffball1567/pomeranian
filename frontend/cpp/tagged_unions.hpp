#pragma once
#include "syntax.hpp"
#include <functional>

namespace source_frontend {
std::string tagged_union_type(const std::string& first, const std::string& second);
bool is_tagged_union_type(const std::string& type);
bool tagged_union_builtin(const std::string& name);
void check_tagged_union(Expression& expr, const std::function<void(Expression&, const std::string&)>& check);
}
