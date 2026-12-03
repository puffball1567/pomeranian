package kir

import "fmt"

// Concrete template arguments select a native callable; they do not make the
// language wrapper generic. Native C++ resolves the specialization and checks
// the exact signature. Class-template arguments stay in the owner type.
func validateNativeObjectTemplates(f *ForeignCPP) error {
	hasArguments := len(f.TemplateArguments) != 0 || len(f.TemplateSpecialization) != 0
	if hasArguments && !nativeFreeOperation(f.ObjectOperation) && !nativeMethodOperation(f.ObjectOperation) {
		return fmt.Errorf("native callable template arguments require a free function, factory or instance method")
	}
	if err := validateForeignTemplateArguments(f.TemplateArguments); err != nil {
		return err
	}
	return validateForeignTemplateSpecialization(f)
}
