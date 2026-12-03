#pragma once
#include "checking.hpp"
#include <functional>

namespace source_frontend {
// Lower a setter on writable value storage to a staged receiver update and
// checked writeback. Index expressions are evaluated once before the receiver.
bool lower_nested_class_setter(Statement& statement, const checking::Binding& root,
    const checking::Signatures& signatures, std::size_t& ordinal,
    const std::function<void(Expression&)>& check_index);
}
