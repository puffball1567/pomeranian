// @koichiro
#include <cstdint>
#include <iostream>
#include <map>
#include <string>
#include <utility>

template <typename K, typename V, typename Predicate>
auto partition(const std::map<K, V>& in, Predicate keep) {
  std::pair<std::map<K, V>, std::map<K, V>> out;
  for (const auto& [key, value] : in) {
    auto& branch = keep(value, key) ? out.first : out.second;
    branch.emplace(key, value);
  }
  return out;
}

std::map<std::string, std::int64_t> make_limits(bool trace) {
  if (trace) std::cout << "receiver\n";
  return {{"soft", 12}, {"hard", 42}, {"warn", 30}};
}

int main() {
  const auto high = partition(make_limits(true), [](auto value, const auto&) { return value >= 20; }).first;
  const auto parts = partition(make_limits(false), [](auto value, const auto& key) { return key != "soft" && value > 0; });
  std::cout << high.size() << ' ' << parts.first.size() << ' ' << parts.second.size() << ' '
            << parts.first.at("hard") << ' ' << parts.second.at("soft") << '\n';

  struct Score { std::uint8_t score; std::string note; };
  const std::map<std::string, Score> scores{{"allow", {42, "record with independent storage"}}, {"deny", {12, "fallback"}}};
  const auto split = partition(scores, [](const Score& value, const auto& key) { return value.score >= 40 && key != "deny"; });
  auto changed = split.first;
  changed.at("allow") = Score{7, "replacement"};
  std::cout << split.first.at("allow").note << ' ' << changed.at("allow").note << ' ' << +split.second.at("deny").score << '\n';

  const std::map<std::int64_t, bool> flags{{-1, true}, {1, false}, {2, true}};
  const auto positive = [](bool, std::int64_t key) { return key > 0; };
  const auto by_key = partition(flags, positive).first;
  const auto partial = partition(flags, positive);
  std::cout << std::boolalpha << by_key.size() << ' ' << partial.second.size() << ' '
            << by_key.at(1) << ' ' << partial.first.at(2) << '\n';

  const std::map<std::string, std::uint8_t> values{{"zero", 0}, {"answer", 42}};
  const auto nonzero = partition(values, [](std::uint8_t v, const auto&) { return v != 0; }).first;
  std::cout << +nonzero.at("answer") << ' ' << partition(flags, positive).first.size() << '\n';
}

// @spatial
// @initcheck
