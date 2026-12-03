package cppfrontendtest

import (
	"fmt"
	"testing"
)

const minmaxSource = `function Evaluate(x:int64):int64{
 min(x);max(x,3);
 return x<0 ? max(x,min(-7,4,12)) : min(max(x,3,9),100);
}function result():int64{return Evaluate(5);}`

func TestCPPFrontendMinMaxDifferential(t *testing.T) {
	checkScalarLoopDifferential(t, minmaxSource, func(x int64) int64 {
		if x < 0 {
			return max(x, min(int64(-7), 4, 12))
		}
		return min(max(x, int64(3), 9), 100)
	})
}

func minmaxWidth[T fixedInteger](t *testing.T, name string) {
	source := fmt.Sprintf(`function Evaluate(x:int64):int64{
  const v=%s(x);const a=%s(9);const b=%s(3);
  const low=min(7,v,a,b);const high=max(v,7,a,b);
  return int64(max(low,min(high,a)));
 }function result():int64{return Evaluate(5);}`, name, name, name)
	checkScalarLoopDifferential(t, source, func(x int64) int64 {
		v, a, b := T(x), T(9), T(3)
		low, high := min(T(7), v, a, b), max(v, T(7), a, b)
		return int64(max(low, min(high, a)))
	})
}

func TestCPPFrontendMinMaxWidths(t *testing.T) {
	t.Run("int8", func(t *testing.T) { minmaxWidth[int8](t, "int8") })
	t.Run("int16", func(t *testing.T) { minmaxWidth[int16](t, "int16") })
	t.Run("int32", func(t *testing.T) { minmaxWidth[int32](t, "int32") })
	t.Run("int64", func(t *testing.T) { minmaxWidth[int64](t, "int64") })
	t.Run("uint8", func(t *testing.T) { minmaxWidth[uint8](t, "uint8") })
	t.Run("uint16", func(t *testing.T) { minmaxWidth[uint16](t, "uint16") })
	t.Run("uint32", func(t *testing.T) { minmaxWidth[uint32](t, "uint32") })
	t.Run("uint64", func(t *testing.T) { minmaxWidth[uint64](t, "uint64") })
}

func TestCPPFrontendMinMaxRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, body := range []string{
		`return min();`, `return max();`, `return min(true);`,
		`return max(1,false);`, `return min(int8(1),uint8(1));`,
		`return int64(min(int8(1),128));`, `return int64(max(-1,uint8(1)));`,
		`const min=1;return min(2);`, `max(1);const max=2;return max;`,
		`let x:uint8=min(256,1);return int64(x);`,
		`return min(18446744073709551615,0);`,
		`return min(Empty());`,
	} {
		out, diagnostic, err := invoke(t, frontend, "function Empty():void{}function result():int64{"+body+"}")
		if err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid min/max accepted: %s: %v", body, err)
		}
	}
}

func TestCPPFrontendMinMaxTraps(t *testing.T) {
	for _, body := range []string{`return min(0,Crash());`, `max(Crash(),0);return 0;`, `return min(0,max(1,Crash()));`} {
		t.Run(body, func(t *testing.T) {
			checkCPPFrontendTrap(t, "function result():int64{"+body+"}function Crash():int64{return 1/0;}")
		})
	}
}
