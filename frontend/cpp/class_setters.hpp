#pragma once
#include "checking.hpp"
#include <functional>

namespace source_frontend {
// Copyable setters return a private value replacement. Owning class setters
// use the checked mutable-borrow path declared in owned_class_setters.hpp.
void lower_class_setter_body(Function& function);
void check_class_accessor_pairs(const checking::Signatures& signatures);
bool lower_class_setter_write(Statement& statement, const checking::Binding& binding,
    const checking::Signatures& signatures,
    std::size_t& ordinal,
    const std::function<void(Expression&, const std::string&)>& check_argument);
}
