#pragma once
#include "array_callback_inference.hpp"
namespace source_frontend {
// Infer the closed callback signature after its receiver/captures are known.
void infer_array_callback_specialization(Expression& value,
    const checking::Scope& scope, checking::Signatures& signatures,
    const std::function<void(Expression&, const std::string&)>& check);
}
