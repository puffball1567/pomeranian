package main

func connectCPPSourceExecutableEntries(rows []backendCapability) {
	for i := range rows {
		if rows[i].ID != "returns" {
			continue
		}
		rows[i].Scope += " Hosted executables accept a zero-argument main(): void in the entry file when result() is absent. The driver calls the void entry once and exits normally with status zero. A selected scalar result() prints its returned value."
		rows[i].Implementation = append(rows[i].Implementation, "frontend/cpp/main.cpp", "frontend/cpp/check.cpp")
		rows[i].Evidence = append(rows[i].Evidence, backendEvidence{"internal/cppfrontendtest/console_main_test.go", "TestCPPFrontendConsoleMainEntrySelection"})
	}
}
