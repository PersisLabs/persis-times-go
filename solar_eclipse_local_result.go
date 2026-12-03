package persistimes

// SolarEclipseLocalResult: port SolarEclipseLocalResult (persis_times/lib/src/model/solar_eclipse/solar_eclipse_local_result.dart).
// Hasil hisab gerhana Matahari lokal (kontak U1–U4, azimut/altitude, magnitudo, obskurasi, durasi).
// Waktu dalam JD.
//
// Field pointer boleh nil (field opsional TS/Dart yang tidak diisi).
type SolarEclipseLocalResult struct {
	Ada             bool                  `json:"ada"`
	Keterangan      string                `json:"keterangan"`
	Besselian       *SolarBesselianResult `json:"besselian"`
	U1TD            *float64              `json:"u1TD"`
	U2TD            *float64              `json:"u2TD"`
	MxTD            *float64              `json:"mxTD"`
	U3TD            *float64              `json:"u3TD"`
	U4TD            *float64              `json:"u4TD"`
	U1UT            *float64              `json:"u1UT"`
	U2UT            *float64              `json:"u2UT"`
	MxUT            *float64              `json:"mxUT"`
	U3UT            *float64              `json:"u3UT"`
	U4UT            *float64              `json:"u4UT"`
	AltU1           *float64              `json:"altU1"`
	AltU2           *float64              `json:"altU2"`
	AltMx           *float64              `json:"altMx"`
	AltU3           *float64              `json:"altU3"`
	AltU4           *float64              `json:"altU4"`
	AzmU1           *float64              `json:"azmU1"`
	AzmU2           *float64              `json:"azmU2"`
	AzmMx           *float64              `json:"azmMx"`
	AzmU3           *float64              `json:"azmU3"`
	AzmU4           *float64              `json:"azmU4"`
	SunEphemeris    *EclipseEphemerisBody `json:"sunEphemeris"`
	MoonEphemeris   *EclipseEphemerisBody `json:"moonEphemeris"`
	Magnitude       *float64              `json:"magnitude"`
	Obscuration     *float64              `json:"obscuration"`
	Jenis           string                `json:"jenis"`
	DurasiGerhana   *float64              `json:"durasiGerhana"`
	DurasiTotalitas *float64              `json:"durasiTotalitas"`
}
