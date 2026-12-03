package kir

import (
	"fmt"
	"strconv"
)

// ForeignTemplateArgument represents either a type or a typed constant.
// Constant values use canonical decimal integers or true/false, never C++ text.
type ForeignTemplateArgument struct {
	Kind  string `json:"kind"`
	Type  Type   `json:"type"`
	Value string `json:"value,omitempty"`
}

func validateForeignTemplateSpecialization(contract *ForeignCPP) error {
	args := contract.TemplateSpecialization
	if len(args) > 16 || len(args) != 0 && len(contract.TemplateArguments) != 0 {
		return fmt.Errorf("native template specialization requires at most 16 arguments and cannot combine with templateArguments")
	}
	for _, arg := range args {
		switch arg.Kind {
		case "type":
			if !foreignTemplateType(arg.Type) {
				return fmt.Errorf("unsupported native template type")
			}
			if arg.Value != "" {
				return fmt.Errorf("template type argument cannot contain a value")
			}
		case "constant":
			if !isRuntimeType(arg.Type) {
				return fmt.Errorf("native template constants require scalar types")
			}
			if arg.Type == TypeBool {
				if arg.Value != "true" && arg.Value != "false" {
					return fmt.Errorf("template boolean constant requires true or false")
				}
				continue
			}
			_, signed := integerTypeWidth(arg.Type)
			if signed {
				n, err := strconv.ParseInt(arg.Value, 10, 64)
				if err != nil || strconv.FormatInt(n, 10) != arg.Value {
					return fmt.Errorf("template integer constant requires canonical decimal")
				}
			} else {
				n, err := strconv.ParseUint(arg.Value, 10, 64)
				if err != nil || strconv.FormatUint(n, 10) != arg.Value {
					return fmt.Errorf("template integer constant requires canonical decimal")
				}
			}
			if err := validateIntegerConstant(arg.Type, arg.Value); err != nil {
				return err
			}
		default:
			return fmt.Errorf("native template argument kind must be type or constant")
		}
	}
	return nil
}
