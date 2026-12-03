package persistimes

// EclipseEphemerisBody: ephemeris satu benda: asensiorekta, deklinasi, semidiameter, paralaks horizontal.
type EclipseEphemerisBody struct {
	Ra  *float64 `json:"ra"`
	Dec *float64 `json:"dec"`
	Sd  *float64 `json:"sd"`
	Hp  *float64 `json:"hp"`
}
