#pragma once
#include "checking.hpp"

namespace source_frontend {
bool map_predicate_operation(const std::string& kind);
void require_map_predicate_operands(const Expression& value);
void prepare_map_predicate_callback(Expression& value, const checking::Scope& scope,
                                    checking::Signatures& signatures);
void check_map_predicate(Expression& value);
}
