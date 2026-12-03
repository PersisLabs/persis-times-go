package persistimes

// LunarEclipseLocalSummary: satu entri daftar gerhana Bulan lokal per rentang tahun Hijriah (port
// LunarEclipseLocalSummary Dart, lunar_eclipse_local_range_result.dart).
type LunarEclipseLocalSummary struct {
	TahunHijri int `json:"tahunHijri"`
	BulanHijri int `json:"bulanHijri"`
	// Kontak gerhana (JD)
	P1 *float64 `json:"p1"`
	U1 *float64 `json:"u1"`
	U2 *float64 `json:"u2"`
	Mx *float64 `json:"mx"`
	U3 *float64 `json:"u3"`
	U4 *float64 `json:"u4"`
	P4 *float64 `json:"p4"`
	// Altitude
	AltP1 *float64 `json:"altP1"`
	AltU1 *float64 `json:"altU1"`
	AltU2 *float64 `json:"altU2"`
	AltMx *float64 `json:"altMx"`
	AltU3 *float64 `json:"altU3"`
	AltU4 *float64 `json:"altU4"`
	AltP4 *float64 `json:"altP4"`
	// Azimut
	AzmP1 *float64 `json:"azmP1"`
	AzmU1 *float64 `json:"azmU1"`
	AzmU2 *float64 `json:"azmU2"`
	AzmMx *float64 `json:"azmMx"`
	AzmU3 *float64 `json:"azmU3"`
	AzmU4 *float64 `json:"azmU4"`
	AzmP4 *float64 `json:"azmP4"`
	// Durasi
	DurasiPenumbral *float64 `json:"durasiPenumbral"`
	DurasiUmbral    *float64 `json:"durasiUmbral"`
	DurasiTotal     *float64 `json:"durasiTotal"`
	// Magnitudo
	MagnitudePenumbral *float64 `json:"magnitudePenumbral"`
	MagnitudeUmbral    *float64 `json:"magnitudeUmbral"`
	// Radius
	RadiusPenumbral *float64 `json:"radiusPenumbral"`
	RadiusUmbral    *float64 `json:"radiusUmbral"`
	// Delta T
	DeltaT *float64 `json:"deltaT"`
	// Elemen Besselian
	Besselian *LunarBesselianResult `json:"besselian"`
	// Data ephemeris saat puncak
	SunData  *EclipseEphemerisBody `json:"sunData"`
	MoonData *EclipseEphemerisBody `json:"moonData"`
	// Jenis gerhana
	Jenis string `json:"jenis"`
}
