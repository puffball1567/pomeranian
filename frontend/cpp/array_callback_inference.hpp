#pragma once
#include "checking.hpp"
#include <functional>

namespace source_frontend {
void infer_array_callback_arguments(Expression& value, const checking::Scope& scope,
    checking::Signatures& signatures,
    const std::function<void(Expression&, const std::string&)>& check);
}
