package cppfrontendtest

import (
	"testing"
)

func TestCPPFrontendConstructorStaticWrites(t *testing.T) {
	m := classStaticSetterModule(t, constructorStaticSource(true), true)
	checkClassStaticSetterMatrix(t, m, func(x, y uint64) []uint64 { v := handwrittenConstructorStatic(x, y); return v[:] }, true)
}
func TestCPPFrontendConstructorStaticStandalone(t *testing.T) {
	m := classStaticSetterModule(t, constructorStaticSource(false), false)
	checkClassStaticSetterMatrix(t, m, func(x, y uint64) []uint64 { v := handwrittenConstructorStatic(x, y); v[7] = 0; v[8] = 0; return v[:] }, false)
}
