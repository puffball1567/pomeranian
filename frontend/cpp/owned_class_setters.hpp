#pragma once
#include "checking.hpp"
#include <functional>

namespace source_frontend {
bool owned_class_setter_receiver(const std::string& type);
// A borrowing setter retains its receiver. Materialize computed RHS values
// before the exclusive call; stable owner arguments keep their passing modes.
void finish_owned_class_setter_write(Statement& statement,
    const checking::Binding& receiver, const std::string& target,
    std::size_t& ordinal,
    const std::function<void(Expression&, const std::string&)>& check_argument);
}
