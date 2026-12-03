package kir

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

func isFloating(t Type) bool { return t == TypeF32 || t == TypeF64 }

var floatingDecimal = regexp.MustCompile(`^-?(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)(?:[eE][+-]?[0-9]+)?$`)

func floatingConstant(t Type, text string) (float64, error) {
	bits := 64
	if t == TypeF32 {
		bits = 32
	}
	if !isFloating(t) || len(text) > 256 || !floatingDecimal.MatchString(text) {
		return 0, fmt.Errorf("invalid floating constant %q for %s", text, t)
	}
	v, err := strconv.ParseFloat(text, bits)
	if err != nil || math.IsInf(v, 0) || math.IsNaN(v) {
		return 0, fmt.Errorf("floating constant %q is outside %s", text, t)
	}
	if v == 0 {
		mantissa := strings.FieldsFunc(text, func(r rune) bool { return r == 'e' || r == 'E' })[0]
		if strings.Trim(mantissa, "-0.") != "" {
			return 0, fmt.Errorf("floating constant %q underflows %s", text, t)
		}
	}
	return v, nil
}

func cppFloatingLiteral(t Type, text string) string {
	v, _ := floatingConstant(t, text) // Validate has already checked the payload.
	bits, suffix := 64, ""
	if t == TypeF32 {
		bits, suffix = 32, "f"
	}
	return strconv.FormatFloat(v, 'x', -1, bits) + suffix
}

func typeUsesFloating(t Type) bool {
	return typeUses(t, func(t Type) bool { return isFloating(t) || isComplex(t) })
}

func moduleUsesFloating(m Module) bool {
	return moduleUsesType(m, func(t Type) bool { return isFloating(t) || isComplex(t) })
}

const cppFloatingPrelude = `
#include <cmath>
#if defined(__FAST_MATH__) || (defined(__FINITE_MATH_ONLY__) && __FINITE_MATH_ONLY__ > 0)
#error "KIR floating-point semantics do not permit fast/finite-only math"
#endif
static_assert(sizeof(float) == 4 && sizeof(double) == 8 &&
              std::numeric_limits<float>::is_iec559 && std::numeric_limits<double>::is_iec559 &&
              std::numeric_limits<float>::digits == 24 && std::numeric_limits<double>::digits == 53,
              "KIR requires IEEE binary32/binary64");

// A stored result rounds at every source operation and prevents contraction
// across operations. The host must retain default round-to-nearest/gradual
// underflow; changing the floating-point environment is outside this profile.
template <typename T> static inline T kir_float_add(T a, T b) noexcept { volatile T result = a + b; return result; }
template <typename T> static inline T kir_float_sub(T a, T b) noexcept { volatile T result = a - b; return result; }
template <typename T> static inline T kir_float_mul(T a, T b) noexcept { volatile T result = a * b; return result; }
template <typename T> static inline T kir_float_div(T a, T b) noexcept { volatile T result = a / b; return result; }
template <typename T> static inline bool kir_float_equal(T a, T b) noexcept { return a == b; }
template <typename T> static inline bool kir_float_not_equal(T a, T b) noexcept { return a != b; }
template <typename T> static inline bool kir_float_less(T a, T b) noexcept { return a < b; }
template <typename T> static inline bool kir_float_less_equal(T a, T b) noexcept { return a <= b; }
template <typename T> static inline bool kir_float_greater(T a, T b) noexcept { return a > b; }
template <typename T> static inline bool kir_float_greater_equal(T a, T b) noexcept { return a >= b; }

` + cppIntegerFloatPrelude + `
template <typename To, typename From> static inline To kir_float_cast(From value) noexcept {
  if constexpr (std::is_integral_v<From>) return kir_integer_float<To>(value);
  if constexpr (std::is_same_v<To, float> && std::is_same_v<From, double>) {
    // Never invoke an out-of-range C++ floating conversion: specify IEEE
    // nearest overflow, including the half-ULP interval above FLT_MAX.
    if (std::isnan(value)) return std::numeric_limits<float>::quiet_NaN();
    constexpr double maximum = 0x1.fffffep127;
    constexpr double overflow = 0x1.ffffffp127;
    if (value > maximum) return value < overflow ? std::numeric_limits<float>::max() : std::numeric_limits<float>::infinity();
    if (value < -maximum) return value > -overflow ? -std::numeric_limits<float>::max() : -std::numeric_limits<float>::infinity();
  }
  volatile To result = static_cast<To>(value);
  return result;
}

`
