package sourcecli

import (
	"flag"
	"go-to-nim/internal/kenbichecks"
	"go-to-nim/internal/sourcecompiler"
	"strings"
)

// CPPDefinesFlag registers build definitions used by the checker and compiler.
func CPPDefinesFlag(flags *flag.FlagSet, o *sourcecompiler.Options) {
	flags.Func("D", "C++ preprocessor definition NAME or NAME=TOKEN (repeatable)", func(value string) error {
		o.CPPDefines = append(o.CPPDefines, value)
		return nil
	})
}

// KenbiChecksFlag adds required axes to the source and project requirements.
func KenbiChecksFlag(f *flag.FlagSet, o *sourcecompiler.Options) {
	f.Func("kenbi-checks", "required Kenbi checks: bounds,initialisation,locks,taggedUnions,references", func(value string) error {
		names := strings.Split(value, ",")
		for i := range names {
			names[i] = strings.TrimSpace(names[i])
		}
		checks, err := kenbichecks.Parse(names)
		if err != nil {
			return err
		}
		o.KenbiChecks |= checks
		return nil
	})
}
