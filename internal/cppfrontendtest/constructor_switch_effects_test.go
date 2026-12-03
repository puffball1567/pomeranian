package cppfrontendtest

import "testing"

func TestCPPFrontendConstructorSwitchEffects(t *testing.T) {
	m := classStaticSetterModule(t, constructorSwitchEffectsSource(true), true)
	checkClassStaticSetterMatrix(t, m, func(n, y uint64) []uint64 { v := handwrittenConstructorSwitchEffects(n, y, true); return v[:] }, true)
}
func TestCPPFrontendConstructorSwitchEffectsStandalone(t *testing.T) {
	m := classStaticSetterModule(t, constructorSwitchEffectsSource(false), false)
	checkClassStaticSetterMatrix(t, m, func(n, y uint64) []uint64 { v := handwrittenConstructorSwitchEffects(n, y, false); return v[:] }, false)
}
