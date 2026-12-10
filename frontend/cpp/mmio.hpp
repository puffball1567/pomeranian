#pragma once
#include "syntax.hpp"
#include <functional>

namespace source_frontend {
void check_mmio(Expression& expr, const std::function<void(Expression&, const std::string&)>& check);
}
