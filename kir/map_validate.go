package kir

import "fmt"

func mapGetResult(t Type) Type {
	return RecordType([]RecordField{{Name: "ok", Type: TypeBool}, {Name: "value", Type: t}})
}

func validateMap(e Expression) error {
	if e.Name != "" || e.Target != "" || e.Value != "" || e.Operator != "" || e.Intrinsic != "" || len(e.Fields) != 0 || len(e.TypeArguments) != 0 {
		return fmt.Errorf("map operation carries unrelated metadata")
	}
	if e.Op == "map-entries" || e.Op == "map-pairs" || e.Op == "map-from-entries" || e.Op == "map-from-pairs" {
		return validateMapEntries(e)
	}
	if e.Op == "map-from-arrays" || e.Op == "map-merge" {
		return validateMapBulk(e)
	}
	if mapSelectionOperation(e.Op) {
		return validateMapSelection(e)
	}
	if e.Op == "map-new" {
		if !isMap(e.Type) || len(e.Arguments) != 0 {
			return fmt.Errorf("map construction requires a concrete Map and no operands")
		}
		return nil
	}
	if len(e.Arguments) == 0 {
		return fmt.Errorf("map operation requires operands")
	}
	key, value, ok := MapInfo(e.Arguments[0].Type)
	if !ok {
		return fmt.Errorf("map operation requires a Map")
	}
	count, result := 2, e.Arguments[0].Type
	switch e.Op {
	case "map-keys":
		count, result = 1, DynamicArrayType(key)
	case "map-values":
		count, result = 1, DynamicArrayType(value)
	case "map-len":
		count, result = 1, TypeI64
	case "map-has":
		result = TypeBool
	case "map-get":
		result = mapGetResult(value)
	case "map-get-or":
		count, result = 3, value
	case "map-set":
		count = 3
	case "map-insert-if-absent", "map-replace":
		count, result = 3, mapGetResult(e.Arguments[0].Type)
	case "map-exchange":
		count, result = 3, mapExchangeResult(e.Arguments[0].Type, value)
	case "map-clear":
		count = 1
	case "map-take":
		result = RecordType([]RecordField{
			{Name: "ok", Type: TypeBool},
			{Name: "value", Type: value},
			{Name: "rest", Type: e.Arguments[0].Type},
		})
	case "map-delete":
	default:
		return fmt.Errorf("unsupported map operation")
	}
	if len(e.Arguments) != count || e.Type != result {
		return fmt.Errorf("map operation operand/result mismatch")
	}
	if count > 1 && e.Arguments[1].Type != key {
		return fmt.Errorf("map key type mismatch")
	}
	if count == 3 && e.Arguments[2].Type != value {
		return fmt.Errorf("map value type mismatch")
	}
	return nil
}
