package kir

import (
	"fmt"
	"regexp"
	"strings"
)

var cppBorrowComments = regexp.MustCompile(`(?s:/\*.*?\*/)|//[^\r\n]*|"(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*'`)
var cppBorrowTokens = regexp.MustCompile(`[A-Za-z_][A-Za-z_0-9]*|[{}();=\[\]]`)

// The first profile is a self-contained annotated leaf adapter. Freezing its
// body avoids checking one header and later including a modified implementation.
// Context-dependent preprocessing requires a richer compilation/input contract.
func cppBorrowHeaderSnapshot(data []byte, functions []Function) (string, error) {
	allowPthread := hasCPPLocks(functions)
	text := string(data)
	if err := rejectNativeReallocVouches(text); err != nil {
		return "", err
	}
	if err := rejectNativeUnsafeVouches(text); err != nil {
		return "", err
	}
	if strings.Contains(text, "__") || strings.Contains(text, "\\\n") || strings.Contains(text, "\\\r\n") {
		return "", fmt.Errorf("Koichiro leaf headers cannot use reserved/context-dependent identifiers or line continuations")
	}
	var out strings.Builder
	var code strings.Builder
	for _, line := range strings.Split(text, "\n") {
		t := strings.TrimSpace(line)
		if strings.Contains(t, "#") {
			if t == "#pragma once" {
				out.WriteByte('\n')
				continue
			}
			switch t {
			case "#include <cstddef>", "#include <cstdint>", "#include <bit>", "#include <type_traits>", "#include <utility>", "#include <cstdlib>", "#include <array>", "#include <limits>":
			case "#include <pthread.h>":
				if !allowPthread {
					return "", fmt.Errorf("Koichiro leaf header requires a lock contract for pthread.h")
				}
			case "#include <csetjmp>":
				if !hasCPPJump(functions) {
					return "", fmt.Errorf("Koichiro leaf header requires a jump contract for csetjmp")
				}
			default:
				return "", fmt.Errorf("Koichiro leaf header requires unconditional supported standard includes: %s", t)
			}
		} else {
			code.WriteString(line)
			code.WriteByte('\n')
		}
		out.WriteString(line)
		out.WriteByte('\n')
	}
	leaf := code.String()
	leaf, err := cppRefcountLeafCode(leaf, cppRefcountContracts(functions))
	if err != nil {
		return "", err
	}
	if hasCPPLockHandoff(functions) {
		record, err := cppHandoffRecordMatch(maskCPPNativeTrivia(leaf))
		if err != nil {
			return "", err
		}
		leaf = leaf[:record[0]] + "\n" + leaf[record[1]:]
	}
	if err := validateCPPBorrowLeafCode(leaf); err != nil {
		return "", err
	}
	return out.String(), nil
}

// This is a conservative envelope check, not a C++ parser or safety analysis.
// Koichiro remains responsible for supported borrow operations; global/persistent
// storage and low-level casts outside this initial envelope are not certified.
func validateCPPBorrowLeafCode(code string) error {
	for _, unsupported := range []string{`R"`, "%:", "<%", "%>", "<:", ":>"} {
		if strings.Contains(code, unsupported) {
			return fmt.Errorf("unsupported C++ leaf-header token")
		}
	}
	tokens := cppBorrowTokens.FindAllString(cppBorrowComments.ReplaceAllString(code, " "), -1)
	for _, token := range tokens {
		switch token {
		case "static", "extern", "thread_local", "const_cast", "reinterpret_cast", "dynamic_cast":
			return fmt.Errorf("Koichiro leaf profile does not certify storage/cast operation %s", token)
		}
	}
	for i := 0; i < len(tokens); {
		if tokens[i] != "inline" {
			return fmt.Errorf("Koichiro leaf headers contain only inline function definitions, not global storage or declarations")
		}
		i++
		hasParameters := false
		for i < len(tokens) && tokens[i] != "{" {
			switch tokens[i] {
			case ";", "=", "[", "]":
				return fmt.Errorf("Koichiro leaf header requires an inline function definition")
			case "(":
				hasParameters = true
			}
			i++
		}
		if i == len(tokens) || !hasParameters {
			return fmt.Errorf("Koichiro leaf header requires a function body")
		}
		depth := 1
		i++
		for i < len(tokens) && depth > 0 {
			if tokens[i] == "{" {
				depth++
			}
			if tokens[i] == "}" {
				depth--
			}
			i++
		}
		if depth != 0 {
			return fmt.Errorf("unbalanced Koichiro leaf function body")
		}
		if i < len(tokens) && tokens[i] == ";" {
			i++
		}
	}
	return nil
}

func cppVerifiedHeaderSnapshots(m Module) (map[string]string, error) {
	out := map[string]string{}
	for _, f := range m.Functions {
		if !f.RequireKoichiro {
			continue
		}
		if err := validateCPPBorrowProof(f); err != nil {
			return nil, err
		}
		if f.koichiroBorrow.snapshot == "" {
			return nil, fmt.Errorf("missing verified header snapshot")
		}
		header := f.ForeignCPP.Header
		if previous, ok := out[header]; ok && previous != f.koichiroBorrow.snapshot {
			return nil, fmt.Errorf("conflicting verified header snapshots")
		}
		out[header] = f.koichiroBorrow.snapshot
	}
	return out, nil
}
