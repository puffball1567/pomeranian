#pragma once
#include "syntax.hpp"
#include <map>

namespace source_frontend {
void inherit_arrow_type_parameters(Function& function, const std::vector<std::string>& names,
    const std::map<std::string, std::string>& constraints);
void forward_arrow_type_parameters(Expression& reference, const Function& function);
}
