package main

func connectCPPSourceCheckedSelfEdits(rows []backendCapability) {
	for i := range rows {
		switch rows[i].ID {
		case "arrays", "slices", "maps", "strings", "automatic-ownership":
		default:
			continue
		}
		rows[i].Scope += " Checked value replacement and remainder extraction can transfer existing storage into the identical destination. Calls, borrowed receivers and reads of the old destination retain snapshots. Dynamic extraction transfers owned elements out of its private buffer and preserves the source value when it is still in use."
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/checked_self_edit_test.go", "TestCPPFrontendCheckedSelfEdits"})
	}
}
