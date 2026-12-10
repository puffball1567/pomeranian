// @koichiro
#pragma once
#include <cstdint>
#include <functional>
namespace key_policy_fixture {
enum class Key : std::uint16_t { Zero = 0, One = 1 };
}
// Managed Map keys must not instantiate a native enum's customized hooks.
namespace std {
template <> struct hash<key_policy_fixture::Key> {
  hash() = delete;
  size_t operator()(key_policy_fixture::Key) const = delete;
};
template <> struct equal_to<key_policy_fixture::Key> {
  equal_to() = delete;
  bool operator()(key_policy_fixture::Key, key_policy_fixture::Key) const = delete;
};
}
// @koichiro
// @spatial
// @initcheck
