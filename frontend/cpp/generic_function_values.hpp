#pragma once
#include "checking.hpp"
namespace source_frontend {
void specialize_function_reference(Expression& value, const checking::Signature& signature,
    const std::string& expected);
}
