package kir

import (
	"fmt"
	"strconv"
)

// Koichiro checks the value against the declared bound. Restrict the operand to
// the shapes for which the emitted assignment preserves the source value and
// a guard's facts cannot become stale after a write to its variable.
func validateMaintainedAssignment(function Function, statement Statement) error {
	_, bounded := function.ParameterMinimums[statement.Name]
	order, ordered := function.ParameterOrders[statement.Name]
	if !contractInteger(statement.Type) || (!bounded && !ordered) {
		return fmt.Errorf("@maintains requires a fixed-width integer parameter with a constant lower bound or parameter relation")
	}
	switch value := statement.Value; value.Op {
	case "constant":
		if err := validateIntegerConstant(statement.Type, value.Value); err != nil {
			return err
		}
		_, signed := integerTypeWidth(statement.Type)
		number, _ := strconv.ParseInt(value.Value, 0, 64)
		if ordered && (order.Strict || signed || number != 0) {
			return fmt.Errorf("@invariant relation parameter %s must not be reassigned from this literal: use a guarded binding", statement.Name)
		}
		return nil
	case "variable":
		if statementsAssignName(function.Body, value.Name) {
			return fmt.Errorf("@maintains source %s is reassigned", value.Name)
		}
		return nil
	default:
		return fmt.Errorf("@maintains requires a fitting integer literal or unreassigned binding")
	}
}
