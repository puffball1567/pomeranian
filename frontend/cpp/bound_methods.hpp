#pragma once
#include "checking.hpp"
#include <functional>

namespace source_frontend::checking {
// A bound value method has one immutable receiver snapshot and a private
// environment prefix. Its visible signature excludes that receiver.
void lower_bound_value_method(Statement& declaration, Scope& scope,
    const Signatures& signatures, std::size_t& ordinal,
    const std::function<void(Expression&)>& check_receiver);
void lower_bound_callable_alias(Statement& declaration, Scope& scope,
    const Signatures& signatures);
void expand_bound_callable_snapshots(std::vector<Statement>& body);
}
