// @koichiro
#include <cstdint>
#include <cstdio>
#include <memory>
#include <vector>

using Owners = std::vector<std::unique_ptr<std::int64_t>>;

// @preserves(keepers, values)
static std::int64_t count(const Owners& keepers, const std::vector<std::int64_t>& values,
                          std::int64_t extra = 0) {
  return static_cast<std::int64_t>(keepers.size() + values.size()) + extra;
}

// @invalidates(items)
static void grow(Owners& items, std::int64_t value = 20) {
  items.push_back(std::make_unique<std::int64_t>(std::int64_t{value}));
}

// @preserves(items)
static void write_first(Owners& items, std::int64_t value) {
  *items.at(0) = value;
}

// @preserves(keepers)
// @invalidates(items)
static std::int64_t advance_arrays(Owners& keepers, Owners& items) {
  const auto measured = count(keepers, {1, 2});
  write_first(keepers, 17);
  grow(items);
  return measured + static_cast<std::int64_t>(items.size());
}

int main() {
  Owners keepers, items;
  keepers.push_back(std::make_unique<std::int64_t>(0));
  items.push_back(std::make_unique<std::int64_t>(0));
  const auto measured = advance_arrays(keepers, items);
  const auto result = *keepers.at(0) + *items.at(1) + measured;
  return std::printf("%lld\n", static_cast<long long>(result)) < 0 ? 1 : 0;
}

// @koichiro
// @spatial
// @initcheck
// @refcheck
