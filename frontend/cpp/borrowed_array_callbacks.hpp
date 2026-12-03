#pragma once
#include "checking.hpp"
namespace source_frontend {
void prepare_borrowed_array_callback(Expression& algorithm, Expression& call,
    const checking::Signature& signature);
void check_borrowed_array_callback(Expression& algorithm,
    const checking::Signatures& signatures);
}
