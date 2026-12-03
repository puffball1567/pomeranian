package cppfrontendtest

import (
	"fmt"
	"strings"
	"testing"
)

// Move fresh initialization into the successful branch while retaining the
// independent status-return Go model and native C++ constructor oracle.
func constructorTryGuardSource(native, inverted bool) string {
	source := constructorTryFieldSource(native)
	const writes = `this.x=n+1;this.text="pending\0\xff"+formatInteger(m);`
	source = strings.Replace(source, writes, "", 1)
	guard := `if(m%7==0){throw m+5;}else{` + writes + `}`
	if inverted {
		guard = `if(m%7!=0){` + writes + `}else{throw m+5;}`
	}
	return strings.Replace(source, `if(m%7==0){throw m+5;}`, guard, 1)
}

func TestCPPFrontendConstructorTryGuardsDifferential(t *testing.T) {
	for _, inverted := range []bool{false, true} {
		t.Run(fmt.Sprint(inverted), func(t *testing.T) {
			m := classStaticSetterModule(t, constructorTryGuardSource(true, inverted), true)
			checkClassStaticSetterMatrix(t, m, func(n, y uint64) []uint64 {
				v := handwrittenConstructorTryFields(n, y, true)
				return v[:]
			}, true)
		})
	}
}

func TestCPPFrontendConstructorTryGuardsReference(t *testing.T) {
	for _, inverted := range []bool{false, true} {
		t.Run(fmt.Sprint(inverted), func(t *testing.T) {
			checkConstructorTryFieldsReference(t, constructorTryGuardSource(true, inverted))
		})
	}
}
