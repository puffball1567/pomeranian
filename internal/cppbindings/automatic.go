package cppbindings

import (
	"bytes"
	"context"
	"fmt"
	"go-to-nim/internal/cppdefine"
	"go-to-nim/kir"
	"strings"
)

// AutomaticHeader enables discovery for the scalar API of one reviewed header.
type AutomaticHeader struct {
	Name        string `json:"name"`
	Header      string `json:"header"`
	Namespace   string `json:"namespace,omitempty"`
	TrustReason string `json:"trustReason"`
}

type ImportRequest struct{ Library, Name string }

func (h AutomaticHeader) selection(name string) DiscoverySelection {
	symbol := name
	if h.Namespace != "" {
		symbol = h.Namespace + "::" + name
	}
	return DiscoverySelection{Name: name, Symbol: symbol, TrustReason: h.TrustReason, scalarOnly: true}
}

func ValidateAutomaticHeaders(headers []AutomaticHeader) error {
	if len(headers) > MaxFunctions {
		return fmt.Errorf("automatic C++ imports exceed 256 headers")
	}
	seen := make(map[string]bool)
	for _, h := range headers {
		if seen[h.Name] {
			return fmt.Errorf("duplicate automatic C++ library %q", h.Name)
		}
		seen[h.Name] = true
		if h.Namespace != "" {
			for _, part := range strings.Split(h.Namespace, "::") {
				if !cppdefine.IsIdentifier(part) {
					return fmt.Errorf("invalid C++ namespace %q for %s", h.Namespace, h.Name)
				}
			}
		}
		plan := DiscoveryPlan{Version: 1, Library: h.Name, Header: h.Header, Functions: []DiscoverySelection{h.selection("AutoImportProbe")}}
		if err := validateDiscoveryPlan(plan); err != nil {
			return fmt.Errorf("automatic C++ library %q: %w", h.Name, err)
		}
	}
	return nil
}

// WithAutomatic discovers requested names, using existing explicit entries
// first. Unconfigured libraries retain the frontend's missing-binding error.
func WithAutomatic(ctx context.Context, explicit *Catalog, headers []AutomaticHeader, requests []ImportRequest, options DiscoveryOptions) (*Catalog, error) {
	if err := ValidateAutomaticHeaders(headers); err != nil {
		return nil, err
	}
	result := &Catalog{libraries: make(map[string]map[string]kir.Function)}
	count := 0
	if explicit != nil {
		for lib, entries := range explicit.libraries {
			copy := make(map[string]kir.Function, len(entries))
			for name, function := range entries {
				copy[name] = function
			}
			result.libraries[lib] = copy
			count += len(entries)
		}
	}
	for _, header := range headers {
		plan := DiscoveryPlan{Version: 1, Library: header.Name, Header: header.Header}
		names := make(map[string]bool)
		entries := result.libraries[header.Name]
		for _, request := range requests {
			if request.Library != header.Name || names[request.Name] || entries[request.Name].ForeignCPP != nil {
				continue
			}
			names[request.Name] = true
			plan.Functions = append(plan.Functions, header.selection(request.Name))
		}
		if len(plan.Functions) == 0 {
			continue
		}
		if len(plan.Functions) > MaxFunctions-count {
			return nil, fmt.Errorf("C++ bindings exceed 256 functions")
		}
		data, err := Discover(ctx, plan, options)
		if err != nil {
			return nil, fmt.Errorf("automatic C++ import from %q: %w", header.Name, err)
		}
		catalog, err := Decode(bytes.NewReader(data))
		if err != nil {
			return nil, err
		}
		if entries == nil {
			entries = make(map[string]kir.Function)
			result.libraries[header.Name] = entries
		}
		for name, function := range catalog.libraries[header.Name] {
			entries[name] = function
			count++
		}
	}
	if count == 0 {
		return nil, nil
	}
	return result, nil
}

func automaticScalar(t kir.Type) bool {
	switch t {
	case kir.TypeBool, kir.TypeI8, kir.TypeI16, kir.TypeI32, kir.TypeI64,
		kir.TypeU8, kir.TypeU16, kir.TypeU32, kir.TypeU64, kir.TypeF32, kir.TypeF64:
		return true
	}
	return false
}
