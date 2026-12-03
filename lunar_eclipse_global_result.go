package persistimes

// LunarEclipseGlobalResult: hasil gerhana Bulan global/geosentrik (port LunarEclipseGlobalResult Dart). Kontak dalam
// JD; nil bila kontak tersebut tidak terjadi.
type LunarEclipseGlobalResult struct {
	IsValid            bool                  `json:"isValid"`
	P1                 *float64              `json:"p1"`
	U1                 *float64              `json:"u1"`
	U2                 *float64              `json:"u2"`
	Mx                 *float64              `json:"mx"`
	U3                 *float64              `json:"u3"`
	U4                 *float64              `json:"u4"`
	P4                 *float64              `json:"p4"`
	DurasiPenumbral    *float64              `json:"durasiPenumbral"`
	DurasiUmbral       *float64              `json:"durasiUmbral"`
	DurasiTotal        *float64              `json:"durasiTotal"`
	MagnitudePenumbral *float64              `json:"magnitudePenumbral"`
	MagnitudeUmbral    *float64              `json:"magnitudeUmbral"`
	RadiusPenumbral    *float64              `json:"radiusPenumbral"`
	RadiusUmbral       *float64              `json:"radiusUmbral"`
	Besselian          *LunarBesselianResult `json:"besselian"`
	Sun                *EclipseEphemerisBody `json:"sun"`
	Moon               *EclipseEphemerisBody `json:"moon"`
	Jenis              string                `json:"jenis"`
}
