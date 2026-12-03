package kir

import "fmt"

func isComplex(t Type) bool { return t == TypeC64 || t == TypeC128 }

func complexComponent(t Type) Type {
	if t == TypeC64 {
		return TypeF32
	}
	return TypeF64
}

func validateComplexExpression(e Expression) error {
	if e.Name != "" || e.Value != "" || e.Target != "" || e.Operator != "" || e.Intrinsic != "" || len(e.TypeArguments) != 0 || len(e.Fields) != 0 {
		return fmt.Errorf("complex operation contains unrelated metadata")
	}
	if e.Op == "complex-new" {
		if !isComplex(e.Type) || len(e.Arguments) != 2 || e.Arguments[0].Type != complexComponent(e.Type) || e.Arguments[1].Type != complexComponent(e.Type) {
			return fmt.Errorf("complex-new requires two matching floating components")
		}
		return nil
	}
	if len(e.Arguments) != 1 || !isComplex(e.Arguments[0].Type) || e.Type != complexComponent(e.Arguments[0].Type) {
		return fmt.Errorf("complex component access requires one complex value and its floating component type")
	}
	return nil
}

func emitCPPComplex(e Expression, args []string) string {
	if e.Op == "complex-new" {
		return cppType(e.Type) + "{" + args[0] + ", " + args[1] + "}"
	}
	field := "real"
	if e.Op == "complex-imag" {
		field = "imag"
	}
	return "(" + args[0] + ")." + field
}

// Runtime complex values are private pairs, not std::complex or C ABI values.
// Arithmetic uses explicitly rounded scalar operations, never C++ complex
// intrinsics whose infinity recovery and contraction differ by toolchain.
const cppComplexPrelude = `
template<class T> struct kir_complex {
  T real{};
  T imag{};
  bool operator==(const kir_complex& other) const noexcept {
    return real == other.real && imag == other.imag;
  }
};
template<class T> static inline kir_complex<T> kir_complex_neg(kir_complex<T> a) noexcept {
  return {-a.real, -a.imag};
}
template<class T> static inline kir_complex<T> kir_complex_add(kir_complex<T> a, kir_complex<T> b) noexcept {
  return {kir_float_add(a.real, b.real), kir_float_add(a.imag, b.imag)};
}
template<class T> static inline kir_complex<T> kir_complex_sub(kir_complex<T> a, kir_complex<T> b) noexcept {
  return {kir_float_sub(a.real, b.real), kir_float_sub(a.imag, b.imag)};
}
template<class T> static inline kir_complex<T> kir_complex_mul(kir_complex<T> a, kir_complex<T> b) noexcept {
  const double ar = a.real, ai = a.imag, br = b.real, bi = b.imag;
  return {kir_float_cast<T>(kir_float_sub(kir_float_mul(ar, br), kir_float_mul(ai, bi))),
          kir_float_cast<T>(kir_float_add(kir_float_mul(ar, bi), kir_float_mul(ai, br)))};
}
// Smith ratio division avoids squaring the denominator. Both widths calculate
// in binary64, then round to their component width. No floating exceptions are
// enabled; zero divisors produce IEEE infinities/NaNs rather than a trap.
template<class T> static inline kir_complex<T> kir_complex_div(kir_complex<T> a, kir_complex<T> b) noexcept {
  double ar = a.real, ai = a.imag, br = b.real, bi = b.imag;
  double x, y;
  if (std::abs(br) >= std::abs(bi)) {
    const double r = kir_float_div(bi, br);
    const double d = kir_float_add(br, kir_float_mul(r, bi));
    x = kir_float_div(kir_float_add(ar, kir_float_mul(ai, r)), d);
    y = kir_float_div(kir_float_sub(ai, kir_float_mul(ar, r)), d);
  } else {
    const double r = kir_float_div(br, bi);
    const double d = kir_float_add(bi, kir_float_mul(r, br));
    x = kir_float_div(kir_float_add(kir_float_mul(ar, r), ai), d);
    y = kir_float_div(kir_float_sub(kir_float_mul(ai, r), ar), d);
  }
  if (std::isnan(x) && std::isnan(y)) {
    const double infinity = std::numeric_limits<double>::infinity();
    if (br == 0 && bi == 0 && (!std::isnan(ar) || !std::isnan(ai))) {
      const double signed_infinity = std::copysign(infinity, br);
      x = kir_float_mul(signed_infinity, ar);
      y = kir_float_mul(signed_infinity, ai);
    } else if ((std::isinf(ar) || std::isinf(ai)) && std::isfinite(br) && std::isfinite(bi)) {
      ar = std::copysign(std::isinf(ar) ? 1.0 : 0.0, ar);
      ai = std::copysign(std::isinf(ai) ? 1.0 : 0.0, ai);
      x = kir_float_mul(infinity, kir_float_add(kir_float_mul(ar, br), kir_float_mul(ai, bi)));
      y = kir_float_mul(infinity, kir_float_sub(kir_float_mul(ai, br), kir_float_mul(ar, bi)));
    } else if ((std::isinf(br) || std::isinf(bi)) && std::isfinite(ar) && std::isfinite(ai)) {
      br = std::copysign(std::isinf(br) ? 1.0 : 0.0, br);
      bi = std::copysign(std::isinf(bi) ? 1.0 : 0.0, bi);
      x = kir_float_mul(0.0, kir_float_add(kir_float_mul(ar, br), kir_float_mul(ai, bi)));
      y = kir_float_mul(0.0, kir_float_sub(kir_float_mul(ai, br), kir_float_mul(ar, bi)));
    }
  }
  return {kir_float_cast<T>(x), kir_float_cast<T>(y)};
}

`
