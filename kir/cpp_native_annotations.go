package kir

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
)

func hasCPPNativeAnnotations(functions []Function) bool {
	return slices.ContainsFunc(functions, Function.hasCPPNativeAnnotation)
}

func (f Function) hasCPPNativeAnnotation() bool {
	return f.CPPCountedBy != nil || f.CPPUnique != "" || f.CPPReturnsInto != ""
}

// Plain named signatures inside a validated inline leaf header. Koichiro parses
// the generated unit and checks exact parameter types separately.
var cppNativeDefinition = regexp.MustCompile(`\binline(?:\s+[A-Za-z_][A-Za-z_0-9:]*)+(?:\s*\*\s*|\s+)([A-Za-z_][A-Za-z_0-9]*)\s*\(([^()]*)\)\s*noexcept\s*\{`)
var cppNativeParameter = regexp.MustCompile(`[A-Za-z_][A-Za-z_0-9]*\s*$`)

func cppBufferPositions(f Function) (int, int) {
	pointer, expanded := -1, 0
	for _, mode := range f.ForeignCPP.ParameterPassing {
		switch mode {
		case "const-buffer":
			if pointer >= 0 {
				return -1, -1
			}
			pointer = expanded
			expanded++
		case "string-buffer", "optional-array-const-buffer":
			expanded++
		}
		expanded++
	}
	if pointer < 0 {
		return -1, -1
	}
	count := pointer + 1
	if order := f.ForeignCPP.NativeArgumentOrder; len(order) != 0 {
		pointer, count = slices.Index(order, pointer), slices.Index(order, count)
	}
	return pointer, count
}

// The frozen definition is shared by all bindings to a native symbol, so its
// contract must agree with the pointer/count pair on every generated wrapper.
func validateCPPNativeAnnotationBindings(functions []Function) error {
	type binding struct {
		pointer, count int
		directive      string
	}
	required := map[string]binding{}
	for _, f := range functions {
		directive := ""
		switch {
		case f.CPPReturnsInto != "":
			directive = "@returns_into"
		case f.CPPCountedBy != nil:
			directive = "@counted_by"
		case f.CPPUnique != "":
			directive = "@unique"
		default:
			continue
		}
		pointer, count := cppBufferPositions(f)
		symbol := f.ForeignCPP.Symbol
		if prior, exists := required[symbol]; !exists || directive == "@returns_into" ||
			(prior.directive == "@unique" && directive == "@counted_by") {
			required[symbol] = binding{pointer, count, directive}
		}
	}
	if len(required) == 0 {
		return nil
	}
	for _, f := range functions {
		if f.ForeignCPP == nil {
			continue
		}
		native := strings.TrimPrefix(f.ForeignCPP.Symbol, "::")
		if expected, ok := required[native]; ok {
			pointer, count := cppBufferPositions(f)
			if pointer != expected.pointer || count != expected.count {
				return fmt.Errorf("C++ import %s disagrees with the %s pointer/count positions for %s",
					f.Name, expected.directive, native)
			}
			if expected.directive == "@returns_into" && foreignPointerResultMode(f.ForeignCPP.ResultPassing) && f.CPPReturnsInto == "" {
				return fmt.Errorf("C++ import %s also requires @returns_into to copy a pointer returned by %s", f.Name, native)
			}
		}
	}
	return nil
}

func cppNativeParameterName(declaration string) string {
	name := cppNativeParameter.FindStringIndex(declaration)
	if name == nil {
		return ""
	}
	typ := strings.TrimSpace(declaration[:name[0]])
	if typ == "" || strings.HasSuffix(typ, ":") {
		return ""
	}
	return strings.TrimSpace(declaration[name[0]:name[1]])
}

func cppNativeAnnotationRequests(functions []Function) (map[string]Function, error) {
	selected := make(map[string]Function)
	for _, f := range functions {
		if !f.hasCPPNativeAnnotation() {
			continue
		}
		symbol := f.ForeignCPP.Symbol
		if previous, ok := selected[symbol]; ok {
			oldPointer, oldCount := cppBufferPositions(previous)
			pointer, count := cppBufferPositions(f)
			if previous.ForeignCPP.BorrowParameter != f.ForeignCPP.BorrowParameter ||
				oldPointer != pointer || oldCount != count ||
				(previous.CPPCountedBy != nil && f.CPPCountedBy != nil && *previous.CPPCountedBy != *f.CPPCountedBy) {
				return nil, fmt.Errorf("conflicting Koichiro pointer contracts for native function %s", symbol)
			}
			if f.CPPCountedBy == nil {
				f.CPPCountedBy = previous.CPPCountedBy
			}
			if f.CPPUnique == "" {
				f.CPPUnique = previous.CPPUnique
			}
			if f.CPPReturnsInto == "" {
				f.CPPReturnsInto = previous.CPPReturnsInto
			}
		}
		selected[symbol] = f
	}
	return selected, nil
}

func cppCountedDeclarationConflict(snapshot string, comments [][]int, start int) bool {
	line, _, _ := strings.Cut(snapshot[start:], "\n")
	first := sort.Search(len(comments), func(i int) bool { return comments[i][0] >= start })
	for _, span := range comments[first:] {
		if span[0] >= start+len(line) {
			break
		}
		comment := snapshot[span[0]:span[1]]
		if (strings.HasPrefix(comment, "//") || strings.HasPrefix(comment, "/*")) &&
			strings.HasPrefix(strings.TrimSpace(comment[2:]), "@counted_by") {
			return true
		}
	}
	return false
}

// Attach source contracts to the frozen native definition, validating names
// against the expanded and permuted argument positions.
func cppNativeAnnotationSnapshot(snapshot string, functions []Function) (string, error) {
	selected, err := cppNativeAnnotationRequests(functions)
	if err != nil {
		return "", err
	}
	code := cppBorrowComments.ReplaceAllStringFunc(snapshot, func(text string) string {
		return strings.Repeat(" ", len(text))
	})
	if hasCPPReturnsInto(functions) {
		if err := validateCPPReturnsIntoAllocation(code); err != nil {
			return "", err
		}
	}
	comments := cppBorrowComments.FindAllStringIndex(snapshot, -1)
	var output strings.Builder
	cursor := 0
	seen := make(map[string]bool)
	for _, match := range cppNativeDefinition.FindAllStringSubmatchIndex(code, -1) {
		name := code[match[2]:match[3]]
		f, ok := selected[name]
		if !ok {
			continue
		}
		if seen[name] {
			return "", fmt.Errorf("Koichiro pointer contracts require one native definition of %s", name)
		}
		seen[name] = true
		parameters := strings.Split(code[match[4]:match[5]], ",")
		pointer, count := cppBufferPositions(f)
		if len(parameters) != foreignNativeArity(f) ||
			cppNativeParameterName(parameters[pointer]) != f.ForeignCPP.BorrowParameter {
			return "", fmt.Errorf("Koichiro pointer contract for %s must name native buffer argument %d", name, pointer+1)
		}
		start, end := match[0], match[1]
		if f.CPPCountedBy != nil {
			if cppNativeParameterName(parameters[count]) != f.CPPCountedBy.Count {
				return "", fmt.Errorf("@counted_by for %s must name native count argument %d", name, count+1)
			}
			if cppCountedDeclarationConflict(snapshot, comments, start) {
				return "", fmt.Errorf("@counted_by for %s conflicts with an annotation later on its declaration line", name)
			}
		}
		output.WriteString(snapshot[cursor:start])
		// Share the declaration's line to preserve existing annotation distances.
		lineStart := strings.LastIndexByte(snapshot[:start], '\n') + 1
		if strings.TrimSpace(snapshot[lineStart:start]) != "" {
			output.WriteByte('\n')
		}
		if f.CPPCountedBy != nil {
			fmt.Fprintf(&output, "/* @counted_by(%s: %s) */ ", f.CPPCountedBy.Pointer, f.CPPCountedBy.Count)
		}
		if f.CPPUnique != "" {
			fmt.Fprintf(&output, "/* @unique(%s) */ ", f.CPPUnique)
		}
		if f.CPPReturnsInto != "" {
			fmt.Fprintf(&output, "/* @returns_into(%s) */ ", f.CPPReturnsInto)
		}
		output.WriteString(snapshot[start:end])
		// Confirm that the operands name values in the declaration.
		fmt.Fprintf(&output, " static_assert(sizeof(decltype(%s)) > 0); ", f.ForeignCPP.BorrowParameter)
		if f.CPPCountedBy != nil {
			fmt.Fprintf(&output, "static_assert(sizeof(decltype(%s)) > 0); ", f.CPPCountedBy.Count)
		}
		cursor = end
	}
	for _, f := range functions {
		if f.hasCPPNativeAnnotation() && !seen[f.ForeignCPP.Symbol] {
			return "", fmt.Errorf("Koichiro pointer contracts require a plain named inline definition of %s", f.ForeignCPP.Symbol)
		}
	}
	output.WriteString(snapshot[cursor:])
	if hasCPPCountedBy(functions) {
		output.WriteString("\n// @spatial file\n")
	}
	if hasCPPReturnsInto(functions) {
		output.WriteString("\n// @refcheck file\n")
	}
	return output.String(), nil
}
