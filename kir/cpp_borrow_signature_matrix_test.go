package kir

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestCPPBorrowScalarSignatureMatrix(t *testing.T) {
	types := []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64, TypeBool}
	checked := 0
	for _, element := range types {
		for _, scalar := range types {
			f := cppBorrowTestFunction()
			f.Parameters = []Value{
				{Name: "bias", Type: scalar, Ownership: OwnershipValue},
				{Name: "input", Type: ArrayType(3, element), Ownership: OwnershipValue},
				{Name: "flag", Type: TypeBool, Ownership: OwnershipValue},
			}
			f.Result = scalar
			f.ForeignCPP.ParameterPassing = []string{"value", "const-buffer", "value"}
			canonical := []string{cppType(scalar), "const " + cppType(element) + "*", "std::size_t", "bool"}
			arguments := []string{"p0", "p1.data()", "p1.size()", "p2"}
			var visit func([]int, []int)
			visit = func(order, rest []int) {
				if len(rest) > 0 {
					for i, value := range rest {
						next := append(append([]int{}, rest[:i]...), rest[i+1:]...)
						visit(append(append([]int{}, order...), value), next)
					}
					return
				}
				f.ForeignCPP.NativeArgumentOrder = order
				if err := validateCPPBorrowProfile(f); err != nil {
					t.Fatal(element, scalar, order, err)
				}
				var wantTypes, wantArguments []string
				for _, i := range order {
					wantTypes = append(wantTypes, canonical[i])
					wantArguments = append(wantArguments, arguments[i])
				}
				if got := cppBorrowNativeTypes(f); !reflect.DeepEqual(got, wantTypes) {
					t.Fatal("checker signature diverged", element, scalar, order, got, wantTypes)
				}
				body := cppForeignBody(f)
				signature := fmt.Sprintf("using kir_target_type = %s (*)(%s) noexcept;", cppType(scalar), strings.Join(wantTypes, ", "))
				call := "kir_target(" + strings.Join(wantArguments, ", ") + ")"
				if !strings.Contains(body, signature) || !strings.Contains(body, call) {
					t.Fatal("native emitter diverged from checked signature/placement", element, scalar, order, body)
				}
				checked++
			}
			visit(nil, []int{0, 1, 2, 3})
		}
	}
	if checked != 9*9*24 {
		t.Fatal("incomplete scalar/signature matrix", checked)
	}
	t.Logf("%d structural signature/call checks (9 buffer element types × 9 scalar/result types × 24 native permutations); not native execution coverage", checked)
}
