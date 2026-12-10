// @koichiro
// @spatial
// @initcheck
#include <cstdint>
#include <iostream>
#include <map>
#include <string>
#include <vector>

static void trace(std::uint64_t value) {
  std::cout << value << ' ';
}

using Table = std::map<std::int64_t, std::int64_t>;
using Predicate = bool (*)(std::int64_t, std::int64_t);

static void emit_entry(const Table& table, std::int64_t key) {
  const auto entry = table.find(key);
  trace(entry != table.end());
  trace(entry == table.end() ? 0 : entry->second);
}

static bool keep_even(std::int64_t value, std::int64_t key) {
  trace(90);
  return (value + key) % 2 == 0;
}

static Table read_table(std::uint64_t tag) {
  trace(tag);
  return {{1, 3}, {2, 7}, {3, 1}};
}

static Predicate read_predicate(std::uint64_t tag) {
  trace(tag);
  return keep_even;
}

int main() {
  Table table;
  for (std::int64_t key = 0; key < 8; ++key) table.emplace(key, key * 2 + 1);
  for (std::int64_t step = 0; step < 12; ++step) {
    Table kept;
    Table accepted;
    Table rejected;
    const auto limit = step * 3;
    for (const auto& [key, value] : table)
      if (value + key >= limit) kept.emplace(key, value);
    for (const auto& [key, value] : table) {
      if (value + key >= limit) accepted.emplace(key, value);
      else rejected.emplace(key, value);
    }
    trace(kept.size());
    trace(accepted.size());
    trace(rejected.size());
    for (std::int64_t key = 0; key < 8; ++key) {
      emit_entry(kept, key);
      emit_entry(accepted, key);
      emit_entry(rejected, key);
      emit_entry(table, key);
    }
  }

  using StringTable = std::map<std::uint8_t, std::vector<std::string>>;
  const StringTable words{{2, {"an owned string that exceeds small-string storage", "second entry"}}, {3, {}}};
  StringTable kept;
  StringTable accepted;
  StringTable rejected;
  for (const auto& [key, values] : words) {
    if (key == 2 && !values.empty()) kept.emplace(key, values);
    if (values.empty()) rejected.emplace(key, values);
    else accepted.emplace(key, values);
  }
  auto changed = accepted.at(2);
  changed.at(0) = "replacement";
  trace(kept.size());
  trace(accepted.size());
  trace(rejected.size());
  trace(rejected.contains(3));
  trace(kept.at(2).at(0) == words.at(2).at(0));
  trace(accepted.at(2).at(0) != changed.at(0));

  const Table alias_test{{1, 7}, {2, 0}};
  trace(alias_test.size());
  Table first;
  for (const auto& [key, value] : alias_test)
    if (alias_test.size() == 2 && value > 0) first.emplace(key, value);
  trace(first.size());
  Table second;
  for (const auto& [key, value] : first)
    if (value != 0) second.emplace(key, value);
  trace(second.at(1));

  const auto to_filter = read_table(10);
  const auto predicate = read_predicate(20);
  Table filtered;
  for (const auto& [key, value] : to_filter)
    if (predicate(value, key)) filtered.emplace(key, value);
  trace(filtered.size());
  trace(filtered.contains(2));
  const Table empty;
  const auto empty_predicate = read_predicate(30);
  for (const auto& [key, value] : empty) empty_predicate(value, key);
  trace(empty.size());
  const auto to_discard = read_table(40);
  const auto discard_predicate = read_predicate(50);
  for (const auto& [key, value] : to_discard) discard_predicate(value, key);
  std::cout << 42 << '\n';
}
