package kir

import (
	"fmt"
	"strings"
)

func verifyCPPReallocControls(source string, functions []Function, runControl func(string, string, func([]byte, string) error) error) error {
	targets, err := cppReallocTargets(source, functions)
	if err != nil {
		return err
	}
	for i, target := range targets {
		line := func(at int) int { return strings.Count(source[:at], "\n") + 1 }
		earlyUse := source[:target.resize] + " *" + target.owner + " = 0;" + source[target.resize:]
		if err := runControl(fmt.Sprintf("realloc-%d-unsettled.cpp", i), earlyUse,
			cppNativeControlRejection("resize", "REALLOC_UNVERIFIED", line(target.resize), "'"+target.owner+"'")); err != nil {
			return err
		}
		leaked := source[:target.releaseStart] + "(void)" + target.owner + ";" + source[target.releaseEnd:]
		if err := runControl(fmt.Sprintf("realloc-%d-leak.cpp", i), leaked,
			cppNativeControlRejection("resize", "LEAK", line(target.allocate), "allocated here")); err != nil {
			return err
		}
	}
	return nil
}
