package main

type cppSurfaceBaseline struct {
	Version     int                 `json:"catalogVersion"`
	Total       int                 `json:"total"`
	Fingerprint string              `json:"goalFingerprint"`
	Summary     []cppSurfaceSummary `json:"summary"`
}

// Version 2 replaces only the enum spelling placeholder. Keep the preceding
// counts explicit so implementation progress cannot appear as a denominator reset.
func cppSurfaceVersion1Baseline() *cppSurfaceBaseline {
	return &cppSurfaceBaseline{Version: 1, Total: 55, Fingerprint: "ef3ee44ea0f9d8e758e66765743517a916e638fe3169987ce1426d765ec81332", Summary: []cppSurfaceSummary{
		{Layer: "low-level", Supported: 6, Partial: 21, Unsupported: 10},
		{Layer: "high-level", Partial: 18},
	}}
}

// Version 3 adds the operator-definition spelling and its first usable scope;
// row IDs, acceptance goals and layer denominators are retained.
func cppSurfaceVersion2Baseline() *cppSurfaceBaseline {
	return &cppSurfaceBaseline{Version: 2, Total: 55, Fingerprint: "c8d521cfb30e3c299d0319847ad72aaf54cdbada8dc0d2d2335d4078c797239b", Summary: []cppSurfaceSummary{
		{Layer: "low-level", Supported: 6, Partial: 22, Unsupported: 9},
		{Layer: "high-level", Partial: 18},
	}}
}

// Version 4 specifies namespace declarations and their first usable scope.
// Preserve the preceding IDs, goals and layer denominators.
func cppSurfaceVersion3Baseline() *cppSurfaceBaseline {
	return &cppSurfaceBaseline{Version: 3, Total: 55, Fingerprint: "3e90a8294cf995ddc242cd24192a027e5eaabbfccfefa7f45e25875a4ef0c9c4", Summary: []cppSurfaceSummary{
		{Layer: "low-level", Supported: 6, Partial: 23, Unsupported: 8},
		{Layer: "high-level", Partial: 18},
	}}
}
