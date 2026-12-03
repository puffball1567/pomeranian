#pragma once
#include "checking.hpp"

namespace source_frontend {
bool has_declared_collection_method(const Expression& call,
                                    const checking::Signatures& signatures);

// Reuse collection intrinsics after property and declared-method lookup. The
// first operand is an already checked receiver wrapped by the caller.
bool lower_collection_method_call(Expression& call,
                                  const checking::Signatures& signatures);
}
