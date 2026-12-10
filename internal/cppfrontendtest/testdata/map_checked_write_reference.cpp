// @koichiro
// @spatial
// @initcheck
#include <cstdint>
#include <iomanip>
#include <iostream>
#include <map>
#include <string>
#include <vector>

static void trace(std::uint64_t value) { std::cout << value << ' '; }
static void bytes(const std::string& value) {
  std::cout << 'h' << std::hex << std::setfill('0');
  for (unsigned char byte : value) std::cout << std::setw(2) << static_cast<unsigned>(byte);
  std::cout << std::dec << ' ';
}

static constexpr int insert_missing = 0;
static constexpr int replace_existing = 1;
static constexpr int exchange_any = 2;

template<class K, class V> struct Edit {
  bool ok;
  V old;
  std::map<K, V> table;
};

template<class K, class V>
static Edit<K, V> write(const std::map<K, V>& source, K key, V value, int policy) {
  const auto saved = source.find(key);
  const bool hit = saved != source.end();
  auto next = source;
  if ((!hit && policy == insert_missing) || (hit && policy == replace_existing) || policy == exchange_any) {
    next.erase(key);
    next.emplace(key, value);
  }
  return {policy == insert_missing ? !hit : hit, hit ? saved->second : V{}, next};
}

using Table = std::map<std::int64_t, std::int64_t>;
static void state(const Table& table, std::int64_t key) {
  const auto entry = table.find(key);
  trace(table.size());
  trace(entry != table.end());
  trace(entry == table.end() ? 0 : entry->second);
}

static void evaluate(std::int64_t key, std::int64_t value) {
  const Table before{{1, 0}, {2, 5}, {4, 42}};
  const auto inserted = write(before, key, value, insert_missing);
  trace(inserted.ok);
  state(inserted.table, key);
  const auto replaced = write(before, key, value, replace_existing);
  trace(replaced.ok);
  state(replaced.table, key);
  const auto exchanged = write(before, key, value, exchange_any);
  trace(exchanged.ok);
  trace(exchanged.old);
  state(exchanged.table, key);
  state(before, key);
}

static void values() {
  const std::map<std::uint8_t, std::int16_t> small{{3, 42}};
  const auto swapped = write(small, std::uint8_t{3}, std::int16_t{4}, exchange_any);
  trace(swapped.ok);
  trace(swapped.old);
  trace(swapped.table.at(3));
  const auto missing = write(small, std::uint8_t{6}, std::int16_t{9}, exchange_any);
  trace(missing.ok);
  trace(missing.old);
  trace(missing.table.at(6));

  const std::map<bool, bool> logical{{false, false}};
  const auto unchanged = write(logical, false, true, insert_missing);
  trace(unchanged.ok);
  trace(unchanged.table.at(false));
  const auto checked = write(logical, false, true, replace_existing);
  trace(checked.ok);
  trace(checked.table.at(false));
}

static void owners() {
  const std::string key("k\0\xff-01234567890123456789", 24);
  const std::string other("k\0\x80-01234567890123456789", 24);
  const std::string old("old\0\xff-01234567890123456789", 26);
  using Words = std::vector<std::string>;
  const std::map<std::string, Words> before{{key, {old, "tail"}}, {other, {}}};
  const Words replacement{std::string("new\x80-01234567890123456789", 25)};
  const auto swap = write(before, key, replacement, exchange_any);
  trace(swap.ok);
  bytes(swap.old.at(0));
  bytes(swap.table.at(key).at(0));
  bytes(before.at(key).at(0));
  trace(swap.table.at(other).size());

  const auto ignored = write(before, other, replacement, insert_missing);
  trace(ignored.ok);
  trace(ignored.table.at(other).size());
  const auto miss = write(before, std::string("missing"), Words{"inserted-01234567890123456789"}, exchange_any);
  trace(miss.ok);
  trace(miss.old.size());
  bytes(miss.table.at("missing").at(0));

  auto current = write(before, key, replacement, exchange_any).table;
  current = write(current, std::string("another"), Words{"more"}, insert_missing).table;
  current = write(current, key, current.at(key), replace_existing).table;
  trace(current.size());
  bytes(current.at(key).at(0));
  bytes(current.at("another").at(0));
  bytes(before.at(key).at(0));
}

using Handler = std::int64_t (*)(std::int64_t);
static std::int64_t increment(std::int64_t value) noexcept { return value + 1; }
static void callables() {
  const std::map<std::string, Handler> table{{"null", nullptr}};
  const auto result = write(table, std::string("null"), Handler{increment}, exchange_any);
  trace(result.ok);
  trace(result.old == nullptr);
  const auto current = result.table.at("null");
  trace((current ? current : increment)(41));
}

static Table source() { trace(70); return {{1, 3}}; }
static std::int64_t key(std::int64_t value) { trace(80); return value; }
static std::int64_t payload(std::int64_t value) { trace(90); return value; }
static Edit<std::int64_t, std::int64_t> effect(std::int64_t key_value, std::int64_t next, int policy) {
  const auto before = source();
  const auto selected = key(key_value);
  return write(before, selected, payload(next), policy);
}
static void effects() {
  const auto ignored = effect(1, 40, insert_missing);
  trace(ignored.ok);
  state(ignored.table, 1);
  const auto missed = effect(9, 41, replace_existing);
  trace(missed.ok);
  state(missed.table, 9);
  const auto inserted = effect(9, 42, exchange_any);
  trace(inserted.ok);
  trace(inserted.old);
  state(inserted.table, 9);
  static_cast<void>(effect(1, 43, exchange_any));
}

int main() {
  for (std::int64_t key = 0; key < 8; ++key) {
    for (std::int64_t value = 0; value < 8; ++value) evaluate(key, value);
  }
  values();
  owners();
  callables();
  effects();
  std::cout << 42 << '\n';
}
