// @koichiro
// @spatial
// @initcheck
#include <cstdint>
#include <iomanip>
#include <iostream>
#include <limits>
#include <map>
#include <string>
#include <vector>

static void trace(std::uint64_t value) { std::cout << value << ' '; }

static void bytes(const std::string& value) {
  std::cout << 'h' << std::hex << std::setfill('0');
  for (unsigned char byte : value) std::cout << std::setw(2) << static_cast<unsigned>(byte);
  std::cout << std::dec << ' ';
}

template<class Table> struct TakeResult {
  bool ok;
  typename Table::mapped_type value;
  Table rest;
};

template<class Table>
static TakeResult<Table> take(const Table& table, const typename Table::key_type& key) {
  const auto hit = table.find(key);
  Table rest;
  for (const auto& [entry_key, value] : table) {
    if (entry_key != key) rest.emplace(entry_key, value);
  }
  if (hit == table.end()) return {false, {}, rest};
  return {true, hit->second, rest};
}

template<class Table> static Table clear(const Table&) { return {}; }

static void evaluate(std::int64_t key) {
  const std::map<std::int64_t, std::uint64_t> table{{-3, 42}, {0, 0}, {17, 5}};
  const auto [ok, value, rest] = take(table, key);
  trace(ok);
  trace(value);
  trace(rest.size());
  trace(rest.contains(key));
  for (const auto entry : {-3, 0, 17}) trace(rest.contains(entry) ? rest.at(entry) : 99);
  trace(table.size());
  trace(clear(rest).size());
}

static void ownership() {
  const std::string key("key\0\xff-01234567890123456789", 26);
  const std::vector<std::string> payload{std::string("data\0\xff-01234567890123456789", 27), "tail"};
  const std::map<std::string, std::vector<std::string>> table{{key, payload}, {"", {}}};
  const auto hit = take(table, key);
  const auto empty = take(table, "");
  const auto miss = take(hit.rest, key);
  auto edited = hit.value;
  edited.at(0) = "modified";
  trace(hit.ok);
  bytes(hit.value.at(0));
  bytes(edited.at(0));
  bytes(table.at(key).at(0));
  trace(empty.ok);
  trace(empty.value.size());
  trace(miss.ok);
  trace(miss.value.size());
  trace(miss.rest.size());
  trace(miss.rest.contains(""));
  auto fresh = clear(table);
  fresh.emplace("fresh", payload);
  trace(fresh.size());
  trace(table.size());
}

static std::map<bool, std::uint64_t> receiver() {
  trace(70);
  return {{true, 42}};
}

static bool key(bool present) { trace(80); return present; }

int main() {
  for (std::int64_t key_value = -256; key_value <= 256; ++key_value) evaluate(key_value);
  evaluate(std::numeric_limits<std::int64_t>::min());
  evaluate(std::numeric_limits<std::int64_t>::max());
  ownership();
  const auto n = take(std::map<std::uint8_t, std::uint64_t>{{255, 42}}, 255);
  trace(n.ok);
  trace(n.value);
  const auto umax = std::numeric_limits<std::uint64_t>::max();
  trace(take(std::map<std::uint64_t, std::uint64_t>{{umax, 42}}, umax).ok);
  const auto table = receiver();
  const auto hit = take(table, key(true));
  trace(hit.ok);
  trace(hit.value);
  const auto discard = receiver();
  static_cast<void>(take(discard, key(false)));
  static_cast<void>(clear(receiver()));
  trace(clear(receiver()).size());
  const auto empty = take(std::map<bool, std::uint64_t>{}, true);
  trace(empty.ok);
  trace(empty.value);
  trace(empty.rest.size());
  std::cout << 42 << '\n';
}
