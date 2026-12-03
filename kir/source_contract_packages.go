package kir

import (
	"fmt"
	"go-to-nim/internal/kenbichecks"
)

func validateKenbiContractPackages(m Module) error {
	seen := map[string]bool{}
	for _, f := range m.Functions {
		p := f.KenbiContractPackage
		if p == nil {
			continue
		}
		if !f.KenbiOwnershipOverlay {
			return fmt.Errorf("KIR function %s: @contracts_for requires a named @contract on the same function", f.Name)
		}
		if err := p.Validate(); err != nil {
			return fmt.Errorf("KIR function %s: %w", f.Name, err)
		}
		if seen[p.Name] {
			return fmt.Errorf("duplicate @contracts_for package %s", p.Name)
		}
		seen[p.Name] = true
	}
	return nil
}

// KenbiContractPackages reports the declared build assumptions for the native unit.
func (m Module) KenbiContractPackages() []kenbichecks.ContractPackage {
	var packages []kenbichecks.ContractPackage
	for _, f := range m.Functions {
		if f.KenbiContractPackage != nil {
			packages = append(packages, *f.KenbiContractPackage)
		}
	}
	return packages
}
