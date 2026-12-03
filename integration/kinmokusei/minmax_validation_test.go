package kirbridge

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBridgeMinMaxAndAliasBoundaries(t *testing.T) {
	for _, source := range []string{
		`function result():int64{return min();}`,
		`function result():int64{return int64(min(true,false));}`,
		`function result():int64{min("a","b");return 0;}`,
		`function result():int64{const x:float32=1;min(x,2);return 0;}`,
		`function result():int64{return min<int64>(1,2);}`,
		`function result():int64{const a:[2]int64=[1,2];return min(...a);}`,
		`function result():int64{return int64(min(uint8(1),256));}`,
		`function result():int64{return min(int64(1),uint32(2));}`,
		`alias Box<T>={value:T};function result():int64{const x:Box<int64,uint32>={value:1};return 0;}`,
		`alias Box<T extends comparable>={value:T};function result():int64{const x:Box<()=>int64>={value:():int64=>1};return 0;}`,
		`alias Pair<T>=[2]T;function result():int64{const x=Pair<int64>([1,2]);return x[0];}`,
		`alias Values<T>=T[];function result():int64{const x:Values<int64>=[1,2];return x[0];}`,
	} {
		path := filepath.Join(t.TempDir(), "invalid.km")
		if err := os.WriteFile(path, []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
		m, err := CheckAndLower([]string{path}, "result")
		if err == nil || len(m.Functions) != 0 {
			t.Fatalf("invalid source accepted: %s (%v)", source, err)
		}
	}
}
