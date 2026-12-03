package kir

// Validate by subtraction before computing endpoints or combined lengths.
// Empty ranges are no-ops; neither source nor target relinquishes its buffer.
func emitCPPOwnedArrayRange(prefix string) string {
	return prefix + "const auto kir_box_bounded = [](auto value, std::size_t limit) noexcept { if constexpr (std::is_signed_v<decltype(value)>) { if (value < 0) return false; } return static_cast<std::uint64_t>(value) <= limit; }; if (!kir_box_bounded(kir_box_arg2, kir_box_arg1.size())) return false; const auto kir_box_first = static_cast<std::size_t>(kir_box_arg2); if (!kir_box_bounded(kir_box_arg3, kir_box_arg1.size() - kir_box_first) || !kir_box_bounded(kir_box_arg3, kir_box_arg0.max_size() - kir_box_arg0.size())) return false; const auto kir_box_count = static_cast<std::size_t>(kir_box_arg3); if (kir_box_count == 0) return true; const auto kir_box_last = kir_box_first + kir_box_count; kir_box_arg0.reserve(kir_box_arg0.size() + kir_box_count); for (auto i = kir_box_first; i < kir_box_last; ++i) kir_box_arg0.push_back(std::move(kir_box_arg1.at(i))); using kir_box_difference = typename std::remove_reference_t<decltype(kir_box_arg1)>::difference_type; kir_box_arg1.erase(kir_box_arg1.begin() + static_cast<kir_box_difference>(kir_box_first), kir_box_arg1.begin() + static_cast<kir_box_difference>(kir_box_last)); return true; }())"
}
