#pragma once
#include "syntax.hpp"
#include <functional>

namespace source_frontend {
bool lower_tuple_rest(Expression& value);
bool lower_tuple_spreads(Expression& value, const std::string& expected,
    const std::function<void(Expression&, const std::string&)>& check);
}
