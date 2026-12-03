package persistimes

// IjtimakGeo: hasil VisibilityEngine.PreHitungIjtimak (extras/visibility-engine.ts).
type IjtimakGeo struct {
	JdIjtimak float64 `json:"jdIjtimak"` // JD ijtimak geosentris
	DeltaT    float64 `json:"deltaT"`    // ΔT (detik) yang dipakai
}
