package kir

import (
	"fmt"
	"sort"
	"strings"
)

const cppNativeFixedScalar = `(?:bool|(?:std::)?u?int(?:8|16|32|64)_t)`

// Preserve byte positions and line numbers while matching declarations.
func maskCPPNativeTrivia(source string) string {
	return cppBorrowComments.ReplaceAllStringFunc(source, func(token string) string {
		masked := []byte(token)
		for i, c := range masked {
			if c != '\r' && c != '\n' {
				masked[i] = ' '
			}
		}
		return string(masked)
	})
}

func cppNativeBodyEnd(code string, start int) int {
	depth := 0
	for i := start; i < len(code); i++ {
		switch code[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

type cppTextEdit struct {
	start, end int
	text       string
}

func applyCPPTextEdits(source string, edits []cppTextEdit) string {
	sort.Slice(edits, func(i, j int) bool { return edits[i].start < edits[j].start })
	var out strings.Builder
	start := 0
	for _, edit := range edits {
		out.WriteString(source[start:edit.start])
		out.WriteString(edit.text)
		start = edit.end
	}
	out.WriteString(source[start:])
	return out.String()
}

type cppNativeFunction struct {
	start, body, end int
	signature        string
	parameters       string
}

func findCPPNativeFunction(code, symbol string) (cppNativeFunction, error) {
	var def cppNativeFunction
	for _, match := range cppNativeDefinition.FindAllStringSubmatchIndex(code, -1) {
		if code[match[2]:match[3]] != symbol {
			continue
		}
		end := cppNativeBodyEnd(code, match[1]-1)
		if def.end != 0 || end < 0 {
			return cppNativeFunction{}, fmt.Errorf("Koichiro annotation requires one inline noexcept definition of %s", symbol)
		}
		def = cppNativeFunction{match[0], match[1], end, strings.TrimSpace(code[match[0]:match[2]]), code[match[4]:match[5]]}
	}
	if def.end == 0 {
		return def, fmt.Errorf("Koichiro annotation requires an inline noexcept definition of %s", symbol)
	}
	return def, nil
}
