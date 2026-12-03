package kir

import "fmt"

func ownedRecordWriteStatement(s Statement) bool {
	return isOwnedRecord(s.Type) && (s.Op == "record-set" || s.Op == "value-set" || s.Op == "value-update")
}

func statementsWriteOwnedRecord(body []Statement, name string) bool {
	for _, s := range body {
		if ownedRecordWriteStatement(s) && s.Name == name {
			return true
		}
		for _, nested := range statementBodies(s) {
			if statementsWriteOwnedRecord(nested, name) {
				return true
			}
		}
	}
	return false
}

// Record field assignment retains the whole owner. Selectors and the RHS may read
// it, but may not invalidate or independently mutate it before the write.
func validateOwnedRecordWrite(s Statement, flow *ownershipFlow, functions map[string]Function) error {
	root := Expression{Op: "variable", Name: s.Name, Type: s.Type}
	if err := validateOwnershipExpression(root, flow, functions); err != nil {
		return err
	}
	if err := validateMutableBorrow(s.Name, flow); err != nil {
		return err
	}
	if err := validateOwnerNotObserved(s.Name, flow); err != nil {
		return err
	}
	operands := append(statementIndices(s), *s.Value)
	for _, e := range operands {
		if expressionConsumesName(e, s.Name, functions) || expressionMutatesName(e, s.Name, functions) {
			return fmt.Errorf("record write cannot mutate or consume owning-record root %s in its selectors or RHS", s.Name)
		}
	}
	return nil
}
