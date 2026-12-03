package minmaxfixture

import "testing"

func TestMinMaxMatrix(t *testing.T) {
	if !minMaxMatrix() {
		t.Fatal("min/max ordered, floating-point, signed-zero, NaN, or evaluation-order matrix failed")
	}
}
