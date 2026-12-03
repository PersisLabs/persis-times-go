package persistimes

// SolarEclipseGlobalResult: port SolarEclipseGlobalResult (persis_times/lib/src/model/solar_eclipse/solar_eclipse_global_result.dart).
// Hasil hisab gerhana Matahari global (kontak P/U/C, koordinat, azimut/altitude, magnitudo, lebar jalur).
// Waktu dalam JD.
//
// Field pointer boleh nil (field opsional TS/Dart yang tidak diisi). Keterangan nil bila tidak terjadi gerhana.
type SolarEclipseGlobalResult struct {
	Ada             bool                        `json:"ada"`
	Keterangan      *string                     `json:"keterangan"`
	Besselian       *SolarBesselianResult       `json:"besselian"`
	P1TD            *float64                    `json:"p1TD"`
	U1TD            *float64                    `json:"u1TD"`
	C1TD            *float64                    `json:"c1TD"`
	U2TD            *float64                    `json:"u2TD"`
	P2TD            *float64                    `json:"p2TD"`
	MxTD            *float64                    `json:"mxTD"`
	P3TD            *float64                    `json:"p3TD"`
	U3TD            *float64                    `json:"u3TD"`
	C2TD            *float64                    `json:"c2TD"`
	U4TD            *float64                    `json:"u4TD"`
	P4TD            *float64                    `json:"p4TD"`
	P1UT            *float64                    `json:"p1UT"`
	U1UT            *float64                    `json:"u1UT"`
	C1UT            *float64                    `json:"c1UT"`
	U2UT            *float64                    `json:"u2UT"`
	P2UT            *float64                    `json:"p2UT"`
	MxUT            *float64                    `json:"mxUT"`
	P3UT            *float64                    `json:"p3UT"`
	U3UT            *float64                    `json:"u3UT"`
	C2UT            *float64                    `json:"c2UT"`
	U4UT            *float64                    `json:"u4UT"`
	P4UT            *float64                    `json:"p4UT"`
	LonP1           *float64                    `json:"lonP1"`
	LonU1           *float64                    `json:"lonU1"`
	LonC1           *float64                    `json:"lonC1"`
	LonU2           *float64                    `json:"lonU2"`
	LonP2           *float64                    `json:"lonP2"`
	LonMx           *float64                    `json:"lonMx"`
	LonP3           *float64                    `json:"lonP3"`
	LonU3           *float64                    `json:"lonU3"`
	LonC2           *float64                    `json:"lonC2"`
	LonU4           *float64                    `json:"lonU4"`
	LonP4           *float64                    `json:"lonP4"`
	LatP1           *float64                    `json:"latP1"`
	LatU1           *float64                    `json:"latU1"`
	LatC1           *float64                    `json:"latC1"`
	LatU2           *float64                    `json:"latU2"`
	LatP2           *float64                    `json:"latP2"`
	LatMx           *float64                    `json:"latMx"`
	LatP3           *float64                    `json:"latP3"`
	LatU3           *float64                    `json:"latU3"`
	LatC2           *float64                    `json:"latC2"`
	LatU4           *float64                    `json:"latU4"`
	LatP4           *float64                    `json:"latP4"`
	AzmP1           *float64                    `json:"azmP1"`
	AzmU1           *float64                    `json:"azmU1"`
	AzmC1           *float64                    `json:"azmC1"`
	AzmU2           *float64                    `json:"azmU2"`
	AzmP2           *float64                    `json:"azmP2"`
	AzmMx           *float64                    `json:"azmMx"`
	AzmP3           *float64                    `json:"azmP3"`
	AzmU3           *float64                    `json:"azmU3"`
	AzmC2           *float64                    `json:"azmC2"`
	AzmU4           *float64                    `json:"azmU4"`
	AzmP4           *float64                    `json:"azmP4"`
	AltP1           *float64                    `json:"altP1"`
	AltU1           *float64                    `json:"altU1"`
	AltC1           *float64                    `json:"altC1"`
	AltU2           *float64                    `json:"altU2"`
	AltP2           *float64                    `json:"altP2"`
	AltMx           *float64                    `json:"altMx"`
	AltP3           *float64                    `json:"altP3"`
	AltU3           *float64                    `json:"altU3"`
	AltC2           *float64                    `json:"altC2"`
	AltU4           *float64                    `json:"altU4"`
	AltP4           *float64                    `json:"altP4"`
	Magnitude       *float64                    `json:"magnitude"`
	Jenis           string                      `json:"jenis"`
	DurasiTotalitas *float64                    `json:"durasiTotalitas"`
	Lebar           *float64                    `json:"lebar"`
	SunEphemeris    *EclipseEphemerisBodyGlobal `json:"sunEphemeris"`
	MoonEphemeris   *EclipseEphemerisBodyGlobal `json:"moonEphemeris"`
}
