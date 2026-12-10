package koichirogate

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const boxEscapeBridgePrefix = "kir_box_supply_escape_"

func addBoxEscapeOwnershipMarkers(code string, ids []string, markers map[ownershipMarker]bool) error {
	if len(ids) == 0 {
		return nil
	}
	lines := strings.Split(code, "\n")
	for _, id := range ids {
		symbol := boxEscapeBridgePrefix + id
		found := false
		for i, line := range lines {
			if !strings.HasPrefix(line, "static void "+symbol+"(") {
				continue
			}
			if found || i == 0 || i+1 >= len(lines) || lines[i-1] != "// @owns(*out)" ||
				lines[i+1] != "  kir_box_store_escape_"+id+"(out, std::move(value));" {
				return fmt.Errorf("generated C++ contains an unexpected Box escape bridge for %s", id)
			}
			markers[ownershipMarker{line: i + 1, function: symbol, effect: "@owns", parameter: "*out"}] = true
			found = true
		}
		if !found {
			return fmt.Errorf("generated C++ is missing the Box escape bridge for %s", id)
		}
	}
	return nil
}

func verifyBoxEscapes(ctx context.Context, o Options, coverage Coverage) error {
	for _, id := range o.BoxEscapeIDs {
		if err := requireVerifiedFlows(coverage, "@escapes", "kir_box_store_escape_"+id, "kir_box_from_escape_"+id); err != nil {
			return err
		}
	}
	data, err := os.ReadFile(o.Files[0])
	if err != nil {
		return err
	}
	sender := strings.Split(string(data), "\n")
	receiver := strings.Split(string(data), "\n")
	unmarked, unclaimed := map[int]string{}, map[int]string{}
	for _, id := range o.BoxEscapeIDs {
		escaped, received := "kir_box_escaped_"+id, "kir_box_received_"+id
		store := "  *out = " + escaped + ";"
		adoption := "  return kir_box_accept_escape_" + id
		var storeFound, receiverFound bool
		for i, line := range sender {
			switch line {
			case store + " // @escapes":
				if storeFound {
					return fmt.Errorf("generated C++ contains duplicate @escapes stores for %s", id)
				}
				storeFound = true
				unmarked[i+1], sender[i] = escaped, store
			case adoption + "(" + received + ");":
				if receiverFound || i < 3 ||
					sender[i-2] != "  "+boxEscapeBridgePrefix+id+"(&"+received+", std::move(value));" ||
					sender[i-1] != "  if (!"+received+") kir_trap();" {
					return fmt.Errorf("generated C++ contains an unexpected Box escape receiver for %s", id)
				}
				receiverFound = true
				unclaimed[i-1], receiver[i] = "kir_box_escape_receiver_"+id, adoption+"(nullptr);"
			}
		}
		if !storeFound || !receiverFound {
			return fmt.Errorf("generated C++ is missing a Box escape store or receiver for %s", id)
		}
	}
	if err := verifyBoxEscapeControl(ctx, o, "unmarked", "ESCAPE_UNCHECKED", sender, unmarked); err != nil {
		return err
	}
	return verifyBoxEscapeControl(ctx, o, "unclaimed", "LEAK", receiver, unclaimed)
}

// The two controls remove the explicit store contract or the receiving
// ownership transfer. They are analyzed only by the checker.
func verifyBoxEscapeControl(ctx context.Context, o Options, name, diagnostic string, code []string, pending map[int]string) error {
	path := filepath.Join(o.WorkDir, "koichiro-"+name+"-escape.cpp")
	if err := os.WriteFile(path, []byte(strings.Join(code, "\n")), 0600); err != nil {
		return err
	}
	report, err := check(ctx, o, []string{path})
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 || len(report.Coverage.UnsafeVouches) != 0 {
		return fmt.Errorf("Koichiro did not reject the %s Box escape control: %v", name, err)
	}
	if _, err := validateScope([]string{path}, report.Scope, o.Checks); err != nil {
		return err
	}
	for _, finding := range report.Findings {
		symbol := pending[finding.Line]
		if symbol != "" && finding.File == path && finding.Code == diagnostic && finding.Severity == "error" &&
			strings.Contains(finding.Message, "'"+symbol+"'") {
			delete(pending, finding.Line)
		}
	}
	if len(pending) != 0 {
		return fmt.Errorf("Koichiro omitted %d %s Box escape findings", len(pending), name)
	}
	return nil
}
