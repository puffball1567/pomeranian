package cppfrontendtest

import "testing"

func TestCPPFrontendConstructorDeferEffects(t *testing.T) {
	m := classStaticSetterModule(t, constructorDeferSource(true), true)
	checkClassStaticSetterMatrix(t, m, func(n, y uint64) []uint64 { v := handwrittenConstructorDefer(n, y, true); return v[:] }, true)
}
func TestCPPFrontendConstructorDeferStandalone(t *testing.T) {
	m := classStaticSetterModule(t, constructorDeferSource(false), false)
	checkClassStaticSetterMatrix(t, m, func(n, y uint64) []uint64 { v := handwrittenConstructorDefer(n, y, false); return v[:] }, false)
}
