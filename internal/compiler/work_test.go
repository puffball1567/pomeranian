package compiler

import (
	"go/token"
	"math/big"
	"testing"
)

func TestCalculateIterations(t *testing.T) {
	tests := []struct {
		name       string
		start      int64
		limit      int64
		step       int64
		operator   token.Token
		iterations int64
		next       int64
		valid      bool
	}{
		{"ascending exclusive", 0, 10, 3, token.LSS, 4, 12, true},
		{"ascending inclusive", 0, 10, 3, token.LEQ, 4, 12, true},
		{"descending exclusive", 10, 0, -3, token.GTR, 4, -2, true},
		{"descending inclusive", 10, 0, -3, token.GEQ, 4, -2, true},
		{"equal inclusive", 5, 5, 2, token.LEQ, 1, 7, true},
		{"already complete", 5, 5, 2, token.LSS, 0, 5, true},
		{"wrong direction", 0, 10, -1, token.LSS, 0, 0, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			iterations, next, valid := calculateIterations(
				big.NewInt(test.start), big.NewInt(test.limit), big.NewInt(test.step), test.operator,
			)
			if valid != test.valid {
				t.Fatalf("valid = %v, want %v", valid, test.valid)
			}
			if !valid {
				return
			}
			if iterations.Int64() != test.iterations || next.Int64() != test.next {
				t.Fatalf("iterations/next = %s/%s, want %d/%d", iterations, next, test.iterations, test.next)
			}
		})
	}
}
