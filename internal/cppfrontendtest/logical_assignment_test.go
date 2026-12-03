package cppfrontendtest

import (
	"fmt"
	"testing"
)

const logicalAssignmentSource = `function Evaluate(x:int64):int64{
 let a=(x&1)===0,b=(x&2)!==0;
 a&&=b;b||=x<0;
 let total=a?1:0;total+=b?2:0;
 for(let i=0;i<4;i++,a||=i===2,b&&=i!==3){
  total+=a?4:0;total+=b?8:0;
 }
 return total+(a===b?16:32);
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendLogicalAssignmentDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, logicalAssignmentSource, func(x int64) int64 {
		a, b := x&1 == 0, x&2 != 0
		a = a && b
		b = b || x < 0
		var total int64
		if a {
			total++
		}
		if b {
			total += 2
		}
		for i := 0; i < 4; {
			if a {
				total += 4
			}
			if b {
				total += 8
			}
			i++
			a = a || i == 2
			b = b && i != 3
		}
		if a == b {
			return total + 16
		}
		return total + 32
	})
}

func strictEqualityWidth[T fixedInteger](t *testing.T, name string) {
	source := fmt.Sprintf(`function Evaluate(x:int64):int64{
  const a=%s(x),b=%s(x+(x&1));
  return (a===b?1:2)+(a!==b?4:8)+(a===0?16:32)+(0!==b?64:128);
 }function result():int64{return Evaluate(5);}`, name, name)
	checkScalarLoopDifferential(t, source, func(x int64) int64 {
		a, b := T(x), T(x+(x&1))
		var result int64
		if a == b {
			result += 1
		} else {
			result += 2
		}
		if a != b {
			result += 4
		} else {
			result += 8
		}
		if a == 0 {
			result += 16
		} else {
			result += 32
		}
		if 0 != b {
			result += 64
		} else {
			result += 128
		}
		return result
	})
}

func TestCPPFrontendStrictEqualityWidths(t *testing.T) {
	t.Run("int8", func(t *testing.T) { strictEqualityWidth[int8](t, "int8") })
	t.Run("int16", func(t *testing.T) { strictEqualityWidth[int16](t, "int16") })
	t.Run("int32", func(t *testing.T) { strictEqualityWidth[int32](t, "int32") })
	t.Run("int64", func(t *testing.T) { strictEqualityWidth[int64](t, "int64") })
	t.Run("uint8", func(t *testing.T) { strictEqualityWidth[uint8](t, "uint8") })
	t.Run("uint16", func(t *testing.T) { strictEqualityWidth[uint16](t, "uint16") })
	t.Run("uint32", func(t *testing.T) { strictEqualityWidth[uint32](t, "uint32") })
	t.Run("uint64", func(t *testing.T) { strictEqualityWidth[uint64](t, "uint64") })
}

func TestCPPFrontendLogicalAssignmentRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, body := range []string{
		`let x=1;x&&=true;return x;`, `let x=true;x||=1;return 0;`,
		`const x=false;x&&=true;return 0;`, `const x=true;x||=false;return 0;`,
		`x&&=true;let x=false;return 0;`, `x||=true;return 0;`,
		`let x=true;return x&&=false;`, `let x=false;x||=Empty();return 0;`,
		`return true===1?1:0;`, `return int8(1)!==uint8(1)?1:0;`,
		`return uint8(1)===256?1:0;`, `return 1====1?1:0;`,
		`let x=true;x&& =false;return 0;`,
	} {
		out, diagnostic, err := invoke(t, frontend, "function Empty():void{}function result():int64{"+body+"}")
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid operator accepted: %s: %v", body, err)
		}
	}
}

func TestCPPFrontendLogicalAssignmentTraps(t *testing.T) {
	for _, body := range []string{`let x=true;x&&=Crash();`, `let x=false;x||=Crash();`} {
		t.Run(body, func(t *testing.T) {
			checkCPPFrontendTrap(t, "function result():int64{"+body+"return 0;}function Crash():boolean{return 1/0===0;}")
		})
	}
}
