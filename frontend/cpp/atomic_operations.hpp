#pragma once
#include "checking.hpp"
#include <string_view>

namespace source_frontend {
std::string atomic_operation(std::string_view name);
bool atomic_query(std::string_view operation);
bool atomic_payload(const std::string& type);
void check_atomic_operation(Expression& value, const std::string& operation, const checking::Scope& scope,
                            const std::function<void(Expression&, const std::string&)>& check);
}
