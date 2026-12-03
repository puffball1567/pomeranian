package kenbigate

import (
	"path/filepath"
	"testing"

	"go-to-nim/internal/kenbichecks"
)

func TestLockRequirementAdvisoryRequiresHelperLocation(t *testing.T) {
	requirement := kenbichecks.LockRequirement{Helper: "read", Lock: "item->mutex"}
	path := filepath.Join(t.TempDir(), "adapter.cpp")
	decl := requirement.Directive() + " inline int read(State* item) noexcept { return item->value; }"
	source := "inline int other() noexcept { return 0; }\n" + decl + "\n"
	note := Finding{File: path, Line: 2, Code: "REQUIRES_LOCK", Severity: "advisory",
		Message: "advisory: callers must already hold 'item->mutex' when calling this. Reviewer: verify every call site holds it."}
	red := Finding{File: path, Line: 3, Code: "REQUIRED_LOCK_NOT_HELD", Severity: "error"}
	remaining, err := ValidateLockFindings(path, source, nil, []kenbichecks.LockRequirement{requirement}, []Finding{note, red})
	if err != nil || len(remaining) != 1 || remaining[0] != red {
		t.Fatalf("expected only the precondition advisory to be consumed: %v %v", remaining, err)
	}
	wrongLine := note
	wrongLine.Line = 1
	for _, c := range []struct {
		name, source string
		findings     []Finding
	}{
		{"missing", source, nil},
		{"wrong line", source, []Finding{wrongLine}},
		{"duplicate advisory", source, []Finding{note, note}},
		{"duplicate declaration", source + decl, []Finding{note}},
		{"unexpected helper", requirement.Directive() + " inline int other() noexcept {}", []Finding{note}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if _, err := ValidateLockFindings(path, c.source, nil, []kenbichecks.LockRequirement{requirement}, c.findings); err == nil {
				t.Fatal("accepted an invalid precondition advisory")
			}
		})
	}
}
