package cppfrontendtest

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"go-to-nim/internal/sourcecompiler"
	"go-to-nim/kir"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

const cImportSource = `import cpp {Reset,Calls,Mix,Bytes,Empty,Text,CString} from "plain";
import cpp {Narrow} from "demo";
const HEADER:[4]uint8=stringToBytes<4>("A\0\xffZ");
const WORD:uint32=fromBytesBE<uint32>(HEADER);
function Evaluate(x:int64):int64{
 Reset();const data=toBytesLE(uint64(x));const empty:[0]uint8=[];
 const mixed=Mix(uint64(x),uint64(WORD));const bytes=Bytes(data);
 assert(Empty(empty)==uint64(0));
 const text=stringFromBytes(HEADER)+formatInteger(uint64(x));
 const textSum=Text(text);const cSum=CString("abc\xff"+formatInteger(uint64(x)));
 assert(Calls()==uint64(5));assert(HEADER[0]==uint8(65));
 return int64(mixed+bytes+textSum+cSum+uint64(Narrow(uint64(x))));
}function result():int64{return Evaluate(1);}`

func cImportCatalog(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(cppImportCatalog(t))
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err = json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	var functions []any
	add := func(name, symbol string, result kir.Type, types []kir.Type, modes []string) {
		parameters := []kir.Value{}
		for i, typ := range types {
			parameters = append(parameters, kir.Value{Name: fmt.Sprintf("p%d", i), Type: typ})
		}
		functions = append(functions, map[string]any{"name": name, "parameters": parameters, "result": result, "contract": kir.ForeignCPP{
			Header: "c_import.h", Symbol: symbol, LanguageLinkage: "c", Effects: "stateful", NoThrow: true, Safety: "trusted",
			TrustReason:      "C11 fixture uses synchronous read-only buffers without retention, callbacks, exceptions or nonlocal exits.",
			ParameterPassing: modes, NoEscape: len(modes) > 0,
		}})
	}
	add("Reset", "c_reset", kir.TypeVoid, nil, nil)
	add("Calls", "c_calls", kir.TypeU64, nil, nil)
	add("Mix", "c_mix", kir.TypeU64, []kir.Type{kir.TypeU64, kir.TypeU64}, nil)
	add("Bytes", "c_bytes", kir.TypeU64, []kir.Type{kir.ArrayType(8, kir.TypeU8)}, []string{"const-buffer"})
	add("Empty", "c_bytes", kir.TypeU64, []kir.Type{kir.ArrayType(0, kir.TypeU8)}, []string{"const-buffer"})
	add("Text", "c_text", kir.TypeU64, []kir.Type{kir.TypeString}, []string{"string-buffer"})
	add("CString", "c_string", kir.TypeU64, []kir.Type{kir.TypeString}, []string{"c-string"})
	doc["libraries"] = append(doc["libraries"].([]any), map[string]any{"name": "plain", "functions": functions})
	data, err = json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "bindings.json")
	if err = os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func checkCImportFixture(t *testing.T) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	data, err := exec.CommandContext(ctx, os.Getenv("KIR_KOICHIRO"), "--format=json", "testdata/c_import.c", "--", "-std=c11", "-Itestdata").Output()
	var report struct {
		Version  int               `json:"version"`
		Tool     string            `json:"tool"`
		Findings []json.RawMessage `json:"findings"`
	}
	if err != nil {
		t.Fatalf("C fixture Koichiro: %v %s", err, data)
	}
	if err = json.Unmarshal(data, &report); err != nil || report.Version != 1 || report.Tool != "koichiro" || report.Findings == nil || len(report.Findings) != 0 {
		t.Fatalf("C fixture report: %s", data)
	}
}

func TestCPPFrontendCImportDifferential(t *testing.T) {
	checkCImportFixture(t)
	checkCPPImportFixture(t)
	data, err := generateCPPImport(t, cImportSource, sourcecompiler.Options{Emit: "kir", CPPBindings: cImportCatalog(t)})
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	symbol := ""
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			symbol = f.Symbol
		}
	}
	if symbol == "" {
		t.Fatal("missing Evaluate")
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(cpp), "#include \"c_import.h\"") != 1 || !strings.Contains(string(cpp), "extern \"C\" {\n#include \"c_import.h\"\n}") {
		t.Fatal("C header linkage lost")
	}
	cpp = append(cpp, []byte("\n#include <iostream>\nint main(){std::int64_t x;while(std::cin>>x)std::cout<<"+symbol+"(x)<<'\\n';}\n")...)
	dir := t.TempDir()
	path := filepath.Join(dir, "program.cpp")
	if err = os.WriteFile(path, cpp, 0600); err != nil {
		t.Fatal(err)
	}
	var input, want strings.Builder
	values := []int64{-9223372036854775808, 9223372036854775807}
	for x := int64(-100); x <= 100; x++ {
		values = append(values, x)
	}
	for _, x := range values {
		fmt.Fprintln(&input, x)
		var bytes [8]byte
		binary.LittleEndian.PutUint64(bytes[:], uint64(x))
		sum := uint64(x)*3 + uint64(binary.BigEndian.Uint32([]byte{'A', 0, 255, 'Z'})) + uint64(uint32(x))
		for _, b := range bytes {
			sum += uint64(b)
		}
		for _, text := range []string{"A\x00\xffZ" + strconv.FormatUint(uint64(x), 10), "abc\xff" + strconv.FormatUint(uint64(x), 10)} {
			for i := 0; i < len(text); i++ {
				sum += uint64(text[i])
			}
		}
		fmt.Fprintln(&want, int64(sum))
	}
	checkMixedNativeOutput(t, dir, path, "testdata/c_import.c", "testdata/cpp_import.cpp", input.String(), want.String())
	t.Log("203 handwritten Go results matched across five modes, with a separately compiled C11 implementation and a native C++ template in the same program")
}

func TestCPPFrontendCImportCompilerMemory(t *testing.T) {
	checkCPPImportCompilerMemory(t, cImportCatalog(t), cImportSource)
}
