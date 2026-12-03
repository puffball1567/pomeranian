package cppfrontendtest

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCPPFrontendNativeConsumingCompilerMemory(t *testing.T) {
	catalog := nativeConsumingCatalog(t)
	prelude := writeNativeClassTemplatePrelude(t, catalog)
	prefix := `import cpp {Make_int64 as Make,Value_int64 as Value,Rvalue_int64 as Rvalue,ConstRvalue_int64 as ConstRvalue,RelayValue_int64 as Relay,Read_int64 as Read} from "consume";`
	programs := []string{nativeConsumingSource(), prefix + `function result():int64{return Value(Make(42));}`, prefix + `function result():int64{return Rvalue(Make(42));}`, prefix + `function result():int64{return ConstRvalue(Make(42));}`, prefix + `function result():int64{let a=Make(42);a=Relay(a);return Read(a);}`, prefix + `function result():int64{const a=Make(42);if(true){return Value(a);}return Rvalue(a);}`}
	var values, escaped []string
	for i := 0; i < 256; i++ {
		values = append(values, fmt.Sprintf("uint8(%d)", i))
		escaped = append(escaped, fmt.Sprintf(`\x%02x`, i))
	}
	programs = append(programs, `const Data:[256]uint8=[`+strings.Join(values, ",")+`];const Text:string=stringFromBytes(Data);function result():string{return Text;}`, `function result():string{return "`+strings.Join(escaped, "")+`";}`, `const Text:string="`+strings.Join(escaped, "")+`";function result():string{return Text;}`, `function result():int64{return 42;`, `function result():string{return "\xg0";}`, `function result():int64{return Missing(1);}`, `import cpp {Missing} from "consume";function result():int64{return 0;}`)
	var cases []standardTextCompilerInput
	plain := buildFrontend(t)
	for _, source := range programs {
		d := writeSourceModules(t, map[string]string{"main.kirsrc": source})
		p := filepath.Join(d, "main.kirsrc")
		_, _, err := invoke(t, plain, "", "--source-file", p, "--cpp-prelude", prelude)
		cases = append(cases, standardTextCompilerInput{p, err != nil})
	}
	checkFrontendModuleMemoryCases(t, cases, "--cpp-prelude", prelude)
	t.Logf("%d compiler graphs include all 256 byte values, native ownership modes and invalid input; byte-identical transport/diagnostics", len(cases))
	// Exercise actual argv paths under the same instrumented compiler builds.
	for _, mode := range []string{"asan", "valgrind"} {
		t.Run("cli-"+mode, func(t *testing.T) {
			binary := plain
			if mode == "asan" {
				binary = buildFrontend(t, "-fsanitize=address,undefined", "-fno-sanitize-recover=all", "-fno-pie", "-no-pie")
			}
			for _, args := range [][]string{{"--pointer-bits", "64"}, {"--data-model", "lp64"}, {"--pointer-bits"}, {"--data-model"}, {"--source-file"}, {"--cpp-prelude"}, {"--module-root"}} {
				const input = `function result():int64{return 42;}`
				out, diagnostic, baselineErr := invoke(t, plain, input, args...)
				expected := append(append([]byte{}, out...), diagnostic...)
				ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
				defer cancel()
				cmd := exec.CommandContext(ctx, binary, args...)
				if mode == "valgrind" {
					flags := []string{"--quiet", "--leak-check=full", "--show-leak-kinds=all", "--errors-for-leak-kinds=all", "--error-exitcode=99", binary}
					cmd = exec.CommandContext(ctx, "valgrind", append(flags, args...)...)
				}
				cmd.Stdin = strings.NewReader(input)
				cmd.Env = append(os.Environ(), "ASAN_OPTIONS=detect_leaks=0:halt_on_error=1", "UBSAN_OPTIONS=halt_on_error=1")
				got, err := cmd.CombinedOutput()
				valid := err == nil
				if baselineErr != nil {
					exit, ok := err.(*exec.ExitError)
					valid = ok && exit.ExitCode() == 1
				}
				if !valid || !bytes.Equal(got, expected) {
					t.Fatal("CLI memory regression", args, err, string(got))
				}
			}
		})
	}
}
