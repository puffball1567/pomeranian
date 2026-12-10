// @koichiro
#pragma once
#include <cstdint>
namespace devices {
enum class Mode : std::uint8_t { Idle=0, Ready=42 };
class Device {
  Mode mode;
public:
  explicit Device(const Mode& initial) noexcept : mode(initial) {}
  Device(const Device&)=delete;
  Device& operator=(const Device&)=delete;
  Device(Device&&) noexcept=default;
  Device& operator=(Device&&) noexcept=default;
  ~Device() noexcept=default;
  Mode read() const noexcept { return mode; }
  void set(const Mode& value) noexcept { mode=value; }
};
}
// @spatial
// @initcheck
// @koichiro
