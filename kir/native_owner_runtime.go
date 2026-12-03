package kir

const cppNativeObjectPrelude = `
#include <type_traits>
#include <utility>
struct kir_native_result_tag {};
template<class T> class kir_native_owner {
  static_assert(std::is_nothrow_move_constructible_v<T> && std::is_nothrow_move_assignable_v<T>);
  static_assert(std::is_nothrow_destructible_v<T>);
  T value;
  template<class F>
  explicit kir_native_owner(kir_native_result_tag, F&& factory)
    noexcept(noexcept(std::forward<F>(factory)())) : value(std::forward<F>(factory)()) {}
public:
  template<class F>
  static kir_native_owner from_result(F&& factory) noexcept(noexcept(std::forward<F>(factory)())) {
    return kir_native_owner(kir_native_result_tag{}, std::forward<F>(factory));
  }
  template<class... Args>
  explicit kir_native_owner(std::in_place_t, Args&&... args)
    noexcept(std::is_nothrow_constructible_v<T, Args&&...>) : value(std::forward<Args>(args)...) {}
  kir_native_owner(const kir_native_owner&) = delete;
  kir_native_owner& operator=(const kir_native_owner&) = delete;
  kir_native_owner(kir_native_owner&&) noexcept = default;
  kir_native_owner& operator=(kir_native_owner&&) noexcept = default;
  const T& get() const noexcept { return value; }
  T& get() noexcept { return value; }
};
`
