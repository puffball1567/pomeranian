package sourcepackages

import (
	"cmp"
	"strings"
)

type version struct {
	core       [3]string
	prerelease string
	build      string
}

func parseVersion(text string) (version, bool) {
	var result version
	precedence, build, hasBuild := strings.Cut(strings.TrimPrefix(text, "v"), "+")
	core, prerelease, hasPrerelease := strings.Cut(precedence, "-")
	parts := strings.Split(core, ".")
	if len(parts) != len(result.core) ||
		(hasPrerelease && !validIdentifiers(prerelease, true)) ||
		(hasBuild && !validIdentifiers(build, false)) {
		return version{}, false
	}
	for i, part := range parts {
		if !decimalIdentifier(part) || leadingZero(part) {
			return version{}, false
		}
		result.core[i] = part
	}
	result.prerelease, result.build = prerelease, build
	return result, true
}

func validIdentifiers(text string, prerelease bool) bool {
	for _, part := range strings.Split(text, ".") {
		if part == "" || (prerelease && leadingZero(part) && decimalIdentifier(part)) {
			return false
		}
		for _, character := range part {
			if !(character >= '0' && character <= '9') &&
				!(character >= 'a' && character <= 'z') &&
				!(character >= 'A' && character <= 'Z') &&
				character != '-' {
				return false
			}
		}
	}
	return true
}

func decimalIdentifier(text string) bool {
	return text != "" && strings.IndexFunc(text, func(character rune) bool {
		return character < '0' || character > '9'
	}) < 0
}

func leadingZero(text string) bool {
	return len(text) > 1 && text[0] == '0'
}

// compare orders release precedence. Build metadata identifies an artifact
// without affecting its precedence.
func (v version) compare(other version) int {
	for i := range v.core {
		if order := compareDecimal(v.core[i], other.core[i]); order != 0 {
			return order
		}
	}
	if v.prerelease == other.prerelease {
		return 0
	}
	if v.prerelease == "" {
		return 1
	}
	if other.prerelease == "" {
		return -1
	}
	left, right := strings.Split(v.prerelease, "."), strings.Split(other.prerelease, ".")
	for i := range min(len(left), len(right)) {
		if order := comparePrereleaseIdentifier(left[i], right[i]); order != 0 {
			return order
		}
	}
	return cmp.Compare(len(left), len(right))
}

func compareDecimal(left, right string) int {
	if order := cmp.Compare(len(left), len(right)); order != 0 {
		return order
	}
	return strings.Compare(left, right)
}

func comparePrereleaseIdentifier(left, right string) int {
	leftNumber, rightNumber := decimalIdentifier(left), decimalIdentifier(right)
	if leftNumber && rightNumber {
		return compareDecimal(left, right)
	}
	if leftNumber {
		return -1
	}
	if rightNumber {
		return 1
	}
	return strings.Compare(left, right)
}
