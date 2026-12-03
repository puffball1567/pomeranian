package switchfixture

import (
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoOracle(t *testing.T) {
	raw, err := os.ReadFile("oracle.txt")
	if err != nil {
		t.Fatal(err)
	}
	want, err := strconv.ParseInt(strings.TrimSpace(string(raw)), 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	if got := Result(); got != want {
		t.Fatalf("Result() = %d, want %d", got, want)
	}
}

func TestValueSwitchMatrix(t *testing.T) {
	if !switchMatrix() {
		t.Fatal("handwritten Go value-switch matrix failed")
	}
}

func TestCaseEvaluationCounts(t *testing.T) {
	tests := []struct {
		input int32
		want  int32
	}{{1, 21}, {2, 32}, {3, 42}, {4, 49}}
	for _, test := range tests {
		if got := evaluationOrder(test.input); got != test.want {
			t.Errorf("evaluationOrder(%d) = %d, want %d", test.input, got, test.want)
		}
	}
}

func TestFallthroughEvaluationCounts(t *testing.T) {
	tests := []struct {
		input int32
		want  int32
	}{{0, 212}, {1, 302}, {9, 309}}
	for _, test := range tests {
		if got := fallthroughEvaluation(test.input); got != test.want {
			t.Errorf("fallthroughEvaluation(%d) = %d, want %d", test.input, got, test.want)
		}
	}
}
