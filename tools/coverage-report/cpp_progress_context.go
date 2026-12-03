package main

// The original source plan and the native correspondence catalog have distinct
// goals and denominators. Reaching a broad source goal cannot close a native row.
type cppSourcePlanSummary struct {
	Inventory      string `json:"inventory"`
	CatalogVersion int    `json:"catalogVersion"`
	Total          int    `json:"total"`
	Usable         int    `json:"usable"`
	Supported      int    `json:"supported"`
	Partial        int    `json:"partial"`
	Pending        int    `json:"pending"`
}

func sourcePlanSummary(rows []backendCapability) cppSourcePlanSummary {
	p := summarizeBackend("cpp-source", rows)
	return cppSourcePlanSummary{
		Inventory: "cpp-source-capability-plan", CatalogVersion: backendCatalogVersion,
		Total: p.Total, Usable: p.Supported + p.Partial,
		Supported: p.Supported, Partial: p.Partial, Pending: p.Unsupported,
	}
}

const cppSourceInventoryNotice = "The first-use rate belongs only to the original 48-goal source capability plan. It is not the reach rate of the separate [native C++ correspondence inventory](cpp-pomeranian-correspondence.md), which also tracks additional low-level families such as inheritance, general references/raw pointers, enums and atomics. A usable Ref or native-class wrapper does not establish general C++ reference or inheritance support. Report the inventory name and denominator with every count; the two inventories are not interchangeable.\n\n"
