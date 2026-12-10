// @koichiro
// @spatial
// @initcheck
#include <algorithm>
#include <array>
#include <cstdint>
#include <iostream>
#include <limits>
#include <map>
#include <string>
#include <vector>

static void trace(std::uint64_t value) { std::cout << value << ' '; }

template<class Key, class Value, class Keys>
static std::map<Key, Value> select_keys(const std::map<Key, Value>& input, const Keys& keys, bool keep) {
  std::map<Key, Value> result;
  for (const auto& [key, value] : input) {
    const bool listed = std::find(keys.begin(), keys.end(), key) != keys.end();
    if (listed == keep) result.emplace(key, value);
  }
  return result;
}

using Numbers = std::map<std::int8_t, std::int64_t>;

static void report(const Numbers& table) {
  trace(table.size());
  const std::array<std::int8_t, 5> probes{-128, -3, 0, 3, 127};
  for (const auto key : probes) {
    const auto item = table.find(key);
    trace(item != table.end());
    trace(item != table.end() ? static_cast<std::uint64_t>(item->second) : 0);
  }
}

static void evaluate(std::int8_t a, std::int8_t b) {
  const Numbers table{{-128, 10}, {-3, 20}, {0, 0}, {3, 30}, {127, 40}};
  const std::array<std::int8_t, 4> fixed{a, b, a, 127};
  const std::vector<std::int8_t> owning{b, a, b};
  report(select_keys(table, fixed, true));
  report(select_keys(table, owning, false));
  report(table);
}

static void ownership() {
  const std::string binary("row\0\xff", 5);
  const std::string long_key = "second key 01234567890123456789";
  const std::map<std::string, std::vector<std::string>> table{
      {binary, {"owner data 01234567890123456789"}}, {long_key, {"another"}}};
  const std::vector<std::string> keys{binary, "absent", binary, long_key};
  const std::array<std::string, 1> removed{long_key};
  const std::array<std::string, 0> empty{};
  const auto picked = select_keys(table, keys, true);
  const auto omitted = select_keys(table, removed, false);
  auto updated = picked;
  updated.at(binary).at(0) = "new";
  trace(picked.size());
  trace(omitted.size());
  trace(updated.at(binary).at(0).size());
  trace(picked.at(binary).at(0).size());
  trace(omitted.at(binary).at(0).size());
  trace(table.at(binary).at(0).size());
  trace(select_keys(table, empty, true).size());
  trace(select_keys(table, empty, false).size());
}

static constexpr auto max_key = std::numeric_limits<std::uint64_t>::max();
static std::map<std::uint64_t, std::int64_t> receiver() { trace(1); return {{0, 10}, {max_key, 42}}; }
static std::vector<std::uint64_t> keys() { trace(2); return {max_key, max_key}; }

int main() {
  const std::array<std::int8_t, 13> positions{-128, -16, -8, -3, -2, -1, 0, 1, 2, 3, 8, 16, 127};
  for (const auto a : positions)
    for (const auto b : positions) evaluate(a, b);
  ownership();
  const std::map<std::uint16_t, std::int64_t> enum_keys{{0, 7}, {65535, 42}};
  const std::array<std::uint16_t, 2> selected_keys{65535, 65535};
  trace(static_cast<std::uint64_t>(select_keys(enum_keys, selected_keys, true).at(65535)));
  trace(static_cast<std::uint64_t>(select_keys(enum_keys, selected_keys, false).at(0)));
  const std::map<bool, std::int64_t> flags{{true, 10}, {false, 20}};
  const std::vector<bool> flag_keys{false, false};
  trace(static_cast<std::uint64_t>(select_keys(flags, flag_keys, true).at(false)));
  trace(static_cast<std::uint64_t>(select_keys(flags, flag_keys, false).at(true)));
  const std::array<bool, 2> all_flags{true, false};
  trace(select_keys(flags, all_flags, false).size());
  const auto table = receiver();
  const auto selected = keys();
  trace(static_cast<std::uint64_t>(select_keys(table, selected, true).at(max_key)));
  const auto discarded_table = receiver();
  const auto discarded_keys = keys();
  static_cast<void>(select_keys(discarded_table, discarded_keys, false));
  std::cout << "42\n";
}
