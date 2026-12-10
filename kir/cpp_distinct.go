package kir

import (
	"fmt"
	"regexp"
	"strings"
)

// CPPDistinctContract names two object parameters of a private native helper.
type CPPDistinctContract struct {
	Helper string `json:"helper"`
	First  string `json:"first"`
	Second string `json:"second"`
}

func hasCPPDistinct(functions []Function) bool {
	for _, f := range functions {
		if f.CPPDistinct != nil {
			return true
		}
	}
	return false
}

func validateCPPDistinctBindings(functions []Function) error {
	type binding struct{ header, symbol string }
	type declaration struct {
		binding
		CPPDistinctContract
	}
	helpers := make(map[string]declaration)
	imports := make(map[binding]CPPDistinctContract)
	for _, f := range functions {
		contract := f.CPPDistinct
		if contract == nil {
			continue
		}
		key := binding{f.ForeignCPP.Header, f.ForeignCPP.Symbol}
		decl := declaration{key, *contract}
		if previous, ok := helpers[contract.Helper]; ok && previous != decl {
			return fmt.Errorf("@distinct helper %s must belong to one adapter in this translation unit", contract.Helper)
		}
		if previous, ok := imports[key]; ok && previous != *contract {
			return fmt.Errorf("annotated imports of %s must agree on @distinct", key.symbol)
		}
		helpers[contract.Helper], imports[key] = decl, *contract
	}
	return nil
}

var cppDistinctDirective = regexp.MustCompile(`^@distinct\b`)

type cppDistinctTarget struct {
	contract              CPPDistinctContract
	helperStart           int
	callStart             int
	argumentStart, argEnd int
	firstObject, scalar   string
	returnType            string
}

func cppDistinctSnapshot(source string, functions []Function) (string, error) {
	for _, token := range cppBorrowComments.FindAllString(source, -1) {
		if (strings.HasPrefix(token, "//") || strings.HasPrefix(token, "/*")) &&
			cppDistinctDirective.MatchString(strings.TrimSpace(token[2:])) {
			return "", fmt.Errorf("declare @distinct at the Pomeranian import for verified native helpers")
		}
	}
	targets, err := cppDistinctTargets(source, functions)
	if err != nil {
		return "", err
	}
	edits := make([]cppTextEdit, 0, len(targets))
	for _, target := range targets {
		contract := target.contract
		marker := "/* @distinct(" + contract.First + ", " + contract.Second + ") */ "
		edits = append(edits, cppTextEdit{target.helperStart, target.helperStart, marker})
	}
	return applyCPPTextEdits(source, edits) + "\n// @koichiro file\n", nil
}

func cppDistinctTargets(source string, functions []Function) ([]cppDistinctTarget, error) {
	code := maskCPPNativeTrivia(source)
	var targets []cppDistinctTarget
	seen := make(map[string]bool)
	for _, f := range functions {
		contract := f.CPPDistinct
		if contract == nil || seen[contract.Helper] {
			continue
		}
		seen[contract.Helper] = true
		target, err := cppDistinctTargetFor(code, f.ForeignCPP.Symbol, *contract)
		if err != nil {
			return nil, err
		}
		targets = append(targets, target)
	}
	return targets, nil
}

func cppDistinctTargetFor(code, adapter string, contract CPPDistinctContract) (cppDistinctTarget, error) {
	helper, err := findCPPNativeFunction(code, contract.Helper)
	if err != nil {
		return cppDistinctTarget{}, err
	}
	root, err := findCPPNativeFunction(code, adapter)
	if err != nil {
		return cppDistinctTarget{}, err
	}
	pointer := `\s*const\s+(` + cppNativeFixedScalar + `)\s*\*\s*`
	signature := regexp.MustCompile(`^` + pointer + regexp.QuoteMeta(contract.First) + `\s*,` +
		pointer + regexp.QuoteMeta(contract.Second) + `\s*$`).FindStringSubmatch(helper.parameters)
	result := regexp.MustCompile(`^inline\s+(` + cppNativeFixedScalar + `)$`).FindStringSubmatch(helper.signature)
	if signature == nil || signature[1] != signature[2] || result == nil {
		return cppDistinctTarget{}, fmt.Errorf("@distinct requires a scalar-result helper with matching const scalar pointers named %s, %s", contract.First, contract.Second)
	}
	const identifier = `[A-Za-z_][A-Za-z_0-9]*`
	name := regexp.QuoteMeta(contract.Helper)
	body := code[root.body:root.end]
	call := regexp.MustCompile(`\b`+name+`\s*\(\s*&\s*(`+identifier+
		`)\s*,\s*&\s*(`+identifier+`)\s*\)`).FindAllStringSubmatchIndex(body, -1)
	if len(call) != 1 || len(regexp.MustCompile(`\b`+name+`\b`).FindAllStringIndex(code, -1)) != 2 {
		return cppDistinctTarget{}, fmt.Errorf("@distinct requires one private call to %s with two direct local addresses", contract.Helper)
	}
	first, second := body[call[0][2]:call[0][3]], body[call[0][4]:call[0][5]]
	for _, object := range []string{first, second} {
		local := regexp.MustCompile(`\b` + regexp.QuoteMeta(signature[1]) + `\s+` +
			regexp.QuoteMeta(object) + `\s*(?:=|\{)`)
		if len(local.FindAllStringIndex(body[:call[0][0]], -1)) != 1 {
			return cppDistinctTarget{}, fmt.Errorf("@distinct requires one initialized local %s named %s", signature[1], object)
		}
	}
	return cppDistinctTarget{contract: contract, helperStart: helper.start, callStart: root.body + call[0][0], argumentStart: root.body + call[0][4],
		argEnd: root.body + call[0][5], firstObject: first, scalar: signature[1], returnType: result[1]}, nil
}
