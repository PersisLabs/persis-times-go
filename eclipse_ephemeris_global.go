package persistimes

// EclipseEphemerisGlobal: data ephemeris global Matahari & Bulan.
type EclipseEphemerisGlobal struct {
	Sun  EclipseEphemerisBodyGlobal `json:"sun"`
	Moon EclipseEphemerisBodyGlobal `json:"moon"`
}
