package persistimes

// SunsetTime: hasil VisibilityEngine.CalcSunset (extras/visibility-engine.ts): JD ghurub (UT) dan ΔT (detik)
// iterasi terakhir.
type SunsetTime struct {
	JdSunset float64 `json:"jdSunset"` // JD (UT) ghurub
	DltT     float64 `json:"dltT"`     // ΔT (detik)
}
