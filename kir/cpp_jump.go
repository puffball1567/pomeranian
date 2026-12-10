package kir

import (
	"fmt"
	"regexp"
	"strings"
)

// CPPJumpContract describes a helper whose jump lands within its adapter.
type CPPJumpContract struct {
	Helper string `json:"helper"`
	Target string `json:"target"`
}

func hasCPPJump(functions []Function) bool {
	for _, f := range functions {
		if f.CPPJump != nil {
			return true
		}
	}
	return false
}

func validateCPPJumpBindings(functions []Function) error {
	type adapter struct {
		header, symbol string
		contract       CPPJumpContract
	}
	byHeader := make(map[string]adapter)
	byHelper := make(map[string]adapter)
	for _, f := range functions {
		jump := f.CPPJump
		if jump == nil {
			continue
		}
		key := adapter{f.ForeignCPP.Header, f.ForeignCPP.Symbol, *jump}
		if previous, ok := byHeader[key.header]; ok && previous != key {
			return fmt.Errorf("Koichiro jump annotations require one adapter and helper per native header")
		}
		if previous, ok := byHelper[jump.Helper]; ok && previous != key {
			return fmt.Errorf("Koichiro jumping helper %s must belong to one native adapter in this translation unit", jump.Helper)
		}
		byHeader[key.header], byHelper[jump.Helper] = key, key
	}
	return nil
}

const (
	cppJumpIdentifier = `[A-Za-z_][A-Za-z_0-9]*`
	cppJumpScalar     = `(?:` + cppJumpIdentifier + `|[0-9]+)`
	cppJumpReturn     = `return\s+` + cppJumpScalar + `(?:\s*\+\s*[0-9]+)?\s*;`
	cppJumpMarker     = "/* @longjmps */ "
)

var (
	cppJumpDirective = regexp.MustCompile(`^@(?:longjmps|longjmps_to)\b`)
	cppJumpPrimitive = regexp.MustCompile(`\b(?:setjmp|longjmp|_setjmp|_longjmp|sigsetjmp|siglongjmp)\b`)
	cppJumpBuffer    = regexp.MustCompile(`\bstd::jmp_buf\s+(` + cppJumpIdentifier + `)\s*;`)
)

type cppJumpPlan struct {
	helperStart int
	jumpLine    int
	callLine    int
	target      CPPJumpContract
}

func cppJumpSnapshot(source string, functions []Function) (string, error) {
	for _, token := range cppBorrowComments.FindAllString(source, -1) {
		if (strings.HasPrefix(token, "//") || strings.HasPrefix(token, "/*")) &&
			cppJumpDirective.MatchString(strings.TrimSpace(token[2:])) {
			return "", fmt.Errorf("declare @longjmps and @longjmps_to at the import or in its native header")
		}
	}
	plan, err := cppJumpPlanFor(source, functions)
	if err != nil {
		return "", err
	}
	return source[:plan.helperStart] + cppJumpMarker + plan.target.marker() +
		source[plan.helperStart:] + "\n// @koichiro file\n", nil
}

func (contract CPPJumpContract) marker() string {
	return "/* @longjmps_to(" + contract.Target + ") */ "
}

func cppJumpPlanFor(source string, functions []Function) (cppJumpPlan, error) {
	var jump *CPPJumpContract
	var adapter string
	for _, f := range functions {
		if f.CPPJump != nil {
			jump, adapter = f.CPPJump, f.ForeignCPP.Symbol
			break
		}
	}
	code := maskCPPNativeTrivia(source)
	helper, err := findCPPNativeFunction(code, jump.Helper)
	if err != nil {
		return cppJumpPlan{}, err
	}
	root, err := findCPPNativeFunction(code, adapter)
	if err != nil {
		return cppJumpPlan{}, err
	}
	parameters, err := validateCPPJumpHelper(code, helper, *jump)
	if err != nil {
		return cppJumpPlan{}, err
	}
	if len(cppJumpPrimitive.FindAllStringIndex(code, -1)) != 2 ||
		len(regexp.MustCompile(`\b`+regexp.QuoteMeta(jump.Helper)+`\b`).FindAllStringIndex(code, -1)) != 2 {
		return cppJumpPlan{}, fmt.Errorf("Koichiro jump profile requires one private helper call and one setjmp/longjmp pair")
	}
	call, err := cppJumpLanding(code, root, jump.Helper, parameters)
	if err != nil {
		return cppJumpPlan{}, err
	}
	direct := cppJumpPrimitive.FindStringIndex(code[helper.body:helper.end])
	line := func(offset int) int { return strings.Count(source[:offset], "\n") + 1 }
	return cppJumpPlan{helper.start, line(helper.body + direct[0]), line(call), *jump}, nil
}

func validateCPPJumpHelper(code string, helper cppNativeFunction, jump CPPJumpContract) (bool, error) {
	header := regexp.MustCompile(`^\s*std::jmp_buf\s*&\s*` + regexp.QuoteMeta(jump.Target) +
		`(?:\s*,\s*bool\s+(` + cppJumpIdentifier + `))?\s*$`).FindStringSubmatch(helper.parameters)
	if strings.Join(strings.Fields(helper.signature), " ") != "inline void" || header == nil {
		return false, fmt.Errorf("@longjmps_to helper %s requires std::jmp_buf& %s and an optional boolean parameter", jump.Helper, jump.Target)
	}
	call := `std::longjmp\s*\(\s*` + regexp.QuoteMeta(jump.Target) + `\s*,\s*[1-9][0-9]*\s*\)\s*;`
	if header[1] != "" {
		call = `if\s*\(\s*` + regexp.QuoteMeta(header[1]) + `\s*\)\s*` + call
	}
	if !regexp.MustCompile(`^\s*` + call + `\s*$`).MatchString(code[helper.body:helper.end]) {
		return false, fmt.Errorf("@longjmps_to helper %s must jump directly to %s", jump.Helper, jump.Target)
	}
	return header[1] != "", nil
}

func cppJumpLanding(code string, root cppNativeFunction, helper string, conditional bool) (int, error) {
	body := code[root.body:root.end]
	buffers := cppJumpBuffer.FindAllStringSubmatchIndex(body, -1)
	if len(buffers) != 1 {
		return 0, fmt.Errorf("Koichiro jump adapter requires one local std::jmp_buf landing")
	}
	buffer := buffers[0]
	before := body[:buffer[0]]
	if strings.Count(before, "{") != strings.Count(before, "}") {
		return 0, fmt.Errorf("Koichiro jump landing must be at native function scope")
	}
	env := regexp.QuoteMeta(body[buffer[2]:buffer[3]])
	call := regexp.QuoteMeta(helper) + `\s*\(\s*` + env
	if conditional {
		call += `\s*,\s*` + cppJumpScalar
	}
	call += `\s*\)\s*;`
	tail := body[buffer[1]:]
	landing := regexp.MustCompile(`^\s*if\s*\(\s*setjmp\s*\(\s*` + env +
		`\s*\)\s*\)\s*\{\s*` + cppJumpReturn + `\s*\}\s*(` + call + `)\s*` + cppJumpReturn + `\s*$`)
	match := landing.FindStringSubmatchIndex(tail)
	if match == nil {
		return 0, fmt.Errorf("Koichiro jump adapter requires a matching setjmp return branch, direct helper call and scalar return")
	}
	return root.body + buffer[1] + match[2], nil
}
