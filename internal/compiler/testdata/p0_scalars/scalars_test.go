package scalars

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

func TestNegativeShiftFails(t *testing.T) {
	deferred := false
	func() {
		defer func() {
			deferred = recover() != nil
		}()
		NegativeShift(int8(-1))
	}()
	if !deferred {
		t.Fatal("negative Go shift did not panic")
	}
}

func TestDivisionByZeroFails(t *testing.T) {
	deferred := false
	func() {
		defer func() {
			deferred = recover() != nil
		}()
		Divide(int32(0))
	}()
	if !deferred {
		t.Fatal("Go integer division by zero did not panic")
	}
}

func TestUnsignedMatrix(t *testing.T) {
	if !unsignedMatrix() {
		t.Fatal("unsigned fixed-width boundary matrix failed")
	}
}

func TestUnsignedDivisionByZeroFails(t *testing.T) {
	deferred := false
	func() {
		defer func() {
			deferred = recover() != nil
		}()
		UnsignedDivide(uint64(0))
	}()
	if !deferred {
		t.Fatal("Go unsigned integer division by zero did not panic")
	}
}
