#pragma once
#include "syntax.hpp"

namespace source_frontend {
Expression tuple_array(Expression source, const std::string& element = "");
bool lower_tuple_method(Expression& value);
bool check_tuple_sequence(Expression& value);
}
