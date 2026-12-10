package kir

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
)

func verifyCPPListControls(source string, functions []Function, runControl func(string, string, func([]byte, string) error) error) error {
	targets, err := cppListTargets(source, functions)
	if err != nil {
		return err
	}
	for i, target := range targets {
		directive := target.contract.directive()
		start := strings.LastIndex(source, "\n"+directive+"\n")
		if start < 0 {
			return fmt.Errorf("missing native @list directive for %s", target.contract.NodeType)
		}
		line := strings.Count(source[:target.loop], "\n") + 1
		head := target.contract.Head
		unlisted := source[:start+1] + source[start+1+len(directive):]
		if err := runControl(fmt.Sprintf("list-%d-unlisted.cpp", i), unlisted, cppListRejection(line, head, "names no intrusive collection")); err != nil {
			return err
		}
		unreleased := source[:target.freeStart] + "(void)" + target.cursor + ";" + source[target.freeEnd:]
		if err := runControl(fmt.Sprintf("list-%d-undrained.cpp", i), unreleased, cppListRejection(line, head, "no element is released")); err != nil {
			return err
		}
	}
	return nil
}

func cppListRejection(line int, head, detail string) func([]byte, string) error {
	return func(data []byte, path string) error {
		var report struct {
			Version  int
			Tool     string
			Findings []struct {
				File, Code, Severity, Message string
				Line                          int
			}
		}
		if err := json.Unmarshal(data, &report); err != nil {
			return fmt.Errorf("invalid Koichiro list control report: %w", err)
		}
		if report.Version == 1 && report.Tool == "koichiro" {
			for _, finding := range report.Findings {
				if finding.Code == "CONTRACT_NOT_HONORED" && finding.Severity == "error" &&
					filepath.Clean(finding.File) == path && finding.Line == line &&
					strings.Contains(finding.Message, "@drains("+head+")") && strings.Contains(finding.Message, detail) {
					return nil
				}
			}
		}
		return fmt.Errorf("Koichiro list control %s lacks the expected @drains(%s) diagnostic on line %d", filepath.Base(path), head, line)
	}
}
