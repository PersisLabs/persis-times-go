package persistimes

// EclipseEphemerisBodyGlobal: ephemeris global satu benda.
type EclipseEphemerisBodyGlobal struct {
	Ra  *float64 `json:"ra"`
	Dec *float64 `json:"dec"`
	Sd  *float64 `json:"sd"`
	Hp  *float64 `json:"hp"`
}
