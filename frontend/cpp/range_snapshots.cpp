// @koichiro
#include "range_snapshots.hpp"
#include "maps.hpp"
#include "map_entries.hpp"
#include "records.hpp"
#include "tuple_sequences.hpp"
#include <stdexcept>
#include <utility>

namespace source_frontend {
bool lower_range_snapshot(Expression& value) {
  const bool paired = value.kind == "range-pair-source";
  if (value.kind != "range-snapshot" && !paired) return false;
  if (value.arguments.size() != 1 || (value.text != "" && value.text != "indexed"))
    throw std::runtime_error("invalid internal range snapshot");
  auto input = std::move(value.arguments.front());
  if (!map_shape(input.type).first.empty()) {
    if (value.text == "indexed")
      throw std::runtime_error("Map .entries() range is unavailable; iterate {key,value} directly or index mapEntries(table).entries()");
    // Own the entry values before entering the loop. No native iterator or
    // borrow into the original table survives a source-body mutation.
    value = Expression{paired ? "map-pairs" : "map-entries", "", {std::move(input)}};
    check_map_entries(value);
  } else {
    value = positional_tuple_type(input.type) ? tuple_array(std::move(input)) : std::move(input);
  }
  return true;
}
}

// @spatial
// @initcheck
