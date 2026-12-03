#pragma once
#include "checking.hpp"

namespace source_frontend {
void mark_borrowed_call_snapshots(Expression& call,
                                  const checking::Signature& signature);
}
