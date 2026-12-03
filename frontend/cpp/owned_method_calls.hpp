#pragma once
#include "checking.hpp"

namespace source_frontend {
bool closed_snapshot_copy_type(const std::string& type);
bool snapshot_owner_argument(const Expression& value);
void mark_owned_method_snapshots(Expression& call, const checking::Signature& signature);
// Called after nominal erasure; default adapters retain their target receiver.
std::map<std::string, std::string> owned_receiver_types(const std::vector<Function>& functions);
}
