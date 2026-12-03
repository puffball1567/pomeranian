package cppfrontendtest

import "testing"

func TestCPPFrontendConstructorCatch(t *testing.T) {
	m := classStaticSetterModule(t, constructorCatchSource(true), true)
	checkClassStaticSetterMatrix(t, m, func(n, y uint64) []uint64 { v := handwrittenConstructorCatch(n, y, true); return v[:] }, true)
}
func TestCPPFrontendConstructorCatchStandalone(t *testing.T) {
	m := classStaticSetterModule(t, constructorCatchSource(false), false)
	checkClassStaticSetterMatrix(t, m, func(n, y uint64) []uint64 { v := handwrittenConstructorCatch(n, y, false); return v[:] }, false)
}
