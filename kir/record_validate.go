package kir

import "fmt"

func validateRecordExpression(e Expression) error {
	switch e.Op {
	case "record-new":
		fields, ok := RecordInfo(e.Type)
		if !ok || len(e.Fields) != len(fields) || len(e.Arguments) != len(fields) {
			return fmt.Errorf("record-new requires every field exactly once")
		}
		seen := map[string]bool{}
		for i, name := range e.Fields {
			_, typ, ok := RecordFieldInfo(e.Type, name)
			if !ok || seen[name] || !assignable(typ, e.Arguments[i].Type) {
				return fmt.Errorf("record-new has incompatible or duplicate field %q", name)
			}
			seen[name] = true
			if e.Arguments[i].Op == "constant" && isRuntimeInteger(typ) {
				if err := validateIntegerConstant(typ, e.Arguments[i].Value); err != nil {
					return err
				}
			}
		}
	case "record-field":
		if len(e.Arguments) != 1 {
			return fmt.Errorf("record-field requires one record")
		}
		_, typ, ok := RecordFieldInfo(e.Arguments[0].Type, e.Name)
		if !ok || typ != e.Type {
			return fmt.Errorf("record-field name or result type is incompatible")
		}
	}
	return nil
}

func validateRecordSet(f Function, s Statement, scope map[string]Type, functions map[string]Function, intrinsics map[string]Intrinsic) error {
	_, typ, ok := recordPath(s.Type, s.Fields)
	if !ok || scope[s.Name] != s.Type || s.Value == nil || s.Condition != nil || len(s.Then) != 0 || len(s.Else) != 0 {
		return fmt.Errorf("record-set requires an in-scope record field path")
	}
	if isOwnedRecord(s.Type) && isMoveOnly(typ) {
		if err := validateOwnedFieldReplacement(typ, s); err != nil {
			return err
		}
	}
	if !assignable(typ, s.Value.Type) {
		return fmt.Errorf("record-set value type is incompatible")
	}
	if err := validateExpression(f, *s.Value, scope, functions, intrinsics); err != nil {
		return err
	}
	if s.Value.Op == "constant" && isRuntimeInteger(typ) {
		return validateIntegerConstant(typ, s.Value.Value)
	}
	return nil
}
