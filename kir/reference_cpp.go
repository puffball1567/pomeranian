package kir

func emitCPPScalarReference(e Expression, args []string) string {
	switch e.Op {
	case "ref-nil":
		return cppType(e.Type) + "{}"
	case "ref-new":
		return "(" + args[0] + ").borrow()"
	case "ref-has":
		return "(" + args[0] + ").has()"
	case "ref-equal":
		return "(" + args[0] + ").same(" + args[1] + ")"
	default:
		return "([&]() noexcept -> " + cppType(e.Type) + " { const auto kir_ref = " + args[0] + "; return " + cppType(e.Type) + "{kir_ref.has(), kir_ref.value()}; }())"
	}
}

const cppScalarRefPrelude = `
template <typename T> class kir_scalar_ref {
  const T* storage = nullptr;
public:
  kir_scalar_ref() noexcept = default;
  explicit kir_scalar_ref(const T* value) noexcept : storage(value) {}
  bool has() const noexcept { return storage != nullptr; }
  T value() const noexcept { return storage ? *storage : T{}; }
  bool same(kir_scalar_ref other) const noexcept { return storage == other.storage; }
};

`
