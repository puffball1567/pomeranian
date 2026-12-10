package kir

import "fmt"

func (m Module) koichiroBoxFinallyTypes() []Type {
	return m.koichiroBoxInsertionTypes(func(s Statement) bool { return s.KoichiroGotoFinally }, "dynamic-box-insert", 3)
}

// KoichiroBoxFinallyIDs identifies each concrete cleanup funnel.
func (m Module) KoichiroBoxFinallyIDs() []string {
	return boxPayloadIDs(m.koichiroBoxFinallyTypes())
}

// Put the cleanup before the adoption in source order so Koichiro sees the
// release before the success-path contract takes over the obligation.
func cppKoichiroBoxFinallyHelpers(payload Type) string {
	return fmt.Sprintf(`
// @adopts(payload)
static void kir_adopt_inserted_box_%[1]s(%[2]s& target, std::uint64_t position, %[3]s* payload) noexcept {
  using difference = %[2]s::difference_type;
  target.insert(target.begin() + static_cast<difference>(position), %[4]s::kir_from_adopted_payload(payload));
}

static bool kir_insert_box_with_cleanup_%[1]s(%[2]s& target, std::uint64_t position, bool nonnegative, %[3]s value) noexcept {
  // @mem kir_box_insert_%[1]s { free: delete, owner: kir_insert_payload_%[1]s }
  %[3]s* kir_insert_payload_%[1]s = new (std::nothrow) %[3]s(std::move(value));
  if (!kir_insert_payload_%[1]s) kir_trap();
  if (nonnegative && position <= target.size() && target.size() != target.max_size()) goto kir_box_insert_commit;
  goto kir_box_insert_cleanup;
  // @goto_finally
kir_box_insert_cleanup:
  delete kir_insert_payload_%[1]s;
  return false;
kir_box_insert_commit:
  kir_adopt_inserted_box_%[1]s(target, position, kir_insert_payload_%[1]s);
  return true;
}
`, boxAdoptionID(payload), cppType(DynamicArrayType(OwnedScalarType(payload))),
		cppType(payload), cppType(OwnedScalarType(payload)))
}

func emitCPPBoxFinallyInsertion(payload Type, receiver, position, value string) string {
	// Stage the receiver and index ahead of the payload. Even on a rejected
	// index, source evaluation constructs the Box before validating the index.
	return fmt.Sprintf(`([&]() noexcept -> bool {
    auto&& kir_box_receiver = %s;
    const auto kir_box_position = %s;
    const bool kir_box_nonnegative = [](auto index) noexcept {
      if constexpr (std::is_signed_v<decltype(index)>) return index >= 0;
      return true;
    }(kir_box_position);
    return kir_insert_box_with_cleanup_%s(kir_box_receiver, static_cast<std::uint64_t>(kir_box_position), kir_box_nonnegative, %s);
  }())`, receiver, position, boxAdoptionID(payload), value)
}
