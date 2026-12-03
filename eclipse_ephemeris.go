package persistimes

// EclipseEphemeris: data ephemeris Matahari & Bulan.
type EclipseEphemeris struct {
	Sun  EclipseEphemerisBody `json:"sun"`
	Moon EclipseEphemerisBody `json:"moon"`
}
