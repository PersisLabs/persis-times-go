package persistimes

// LunarEclipseGlobalSummary: satu entri daftar gerhana Bulan global per rentang tahun Hijriah (port
// LunarEclipseGlobalSummary Dart, lunar_eclipse_global_range_result.dart).
type LunarEclipseGlobalSummary struct {
	TahunHijri      int                   `json:"tahunHijri"`
	BulanHijri      int                   `json:"bulanHijri"`
	P1              *float64              `json:"p1"`
	U1              *float64              `json:"u1"`
	U2              *float64              `json:"u2"`
	Mx              *float64              `json:"mx"`
	U3              *float64              `json:"u3"`
	U4              *float64              `json:"u4"`
	P4              *float64              `json:"p4"`
	DurasiPenumbral *float64              `json:"durasiPenumbral"`
	DurasiUmbral    *float64              `json:"durasiUmbral"`
	DurasiTotal     *float64              `json:"durasiTotal"`
	Besselian       *LunarBesselianResult `json:"besselian"`
	Sun             *EclipseEphemerisBody `json:"sun"`
	Moon            *EclipseEphemerisBody `json:"moon"`
	Jenis           string                `json:"jenis"`
}
