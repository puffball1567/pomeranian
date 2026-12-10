// Package cppdefine handles the object-like definitions shared by Koichiro and C++ compilation.
package cppdefine

import (
	"fmt"
	"regexp"
	"strings"
)

type Definition struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

var identifier = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
var token = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

func IsIdentifier(name string) bool { return identifier.MatchString(name) }

func (d Definition) String() string {
	if d.Value == "" {
		return d.Name
	}
	return d.Name + "=" + d.Value
}

func Validate(definitions []Definition) error {
	seen := make(map[string]bool, len(definitions))
	for _, d := range definitions {
		if !IsIdentifier(d.Name) || (d.Value != "" && !token.MatchString(d.Value)) {
			return fmt.Errorf("invalid C++ preprocessor definition %q; expected NAME or NAME=TOKEN", d)
		}
		if seen[d.Name] {
			return fmt.Errorf("duplicate C++ preprocessor definition %s", d.Name)
		}
		seen[d.Name] = true
	}
	return nil
}

func Parse(values []string) ([]Definition, error) {
	definitions := make([]Definition, 0, len(values))
	for _, text := range values {
		name, value, assigned := strings.Cut(text, "=")
		if assigned && value == "" {
			return nil, fmt.Errorf("empty value in C++ preprocessor definition %q", text)
		}
		definitions = append(definitions, Definition{Name: name, Value: value})
	}
	return definitions, Validate(definitions)
}
