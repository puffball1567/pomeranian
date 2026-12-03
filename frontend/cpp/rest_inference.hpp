#pragma once
#include "syntax.hpp"
#include <functional>

namespace source_frontend {
std::string infer_rest_array_type(Expression& array,
    const std::function<void(Expression&)>& check);
}
