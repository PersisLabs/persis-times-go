package persistimes

// SolarEclipseGlobalRangeHijri: daftar gerhana Matahari global (hanya Ada == true) untuk rentang tahun Hijriah.
// timeScale tidak dipakai (TD & UT selalu diisi), dipertahankan sesuai Dart.
func (se *SolarEclipseService) SolarEclipseGlobalRangeHijri(tahunAwalH, tahunAkhirH int, timeScale TimeScale) []SolarEclipseGlobalSummary {
	// CATATAN: parameter timeScale tidak dipakai di Dart (TD & UT selalu diisi).
	hasil := []SolarEclipseGlobalSummary{}

	for thn := tahunAwalH; thn <= tahunAkhirH; thn++ {
		for bln := 1; bln <= 12; bln++ {
			e := se.SolarEclipseGlobal(bln, thn)

			if e == nil || !e.Ada {
				continue
			}

			hasil = append(hasil,
				SolarEclipseGlobalSummary{
					TahunHijri: thn,
					BulanHijri: bln,

					P1TD:  e.P1TD,
					U1TD:  e.U1TD,
					C1TD:  e.C1TD,
					U2TD:  e.U2TD,
					P2TD:  e.P2TD,
					MxTD:  e.MxTD,
					P3TD:  e.P3TD,
					U3TD:  e.U3TD,
					C2TD:  e.C2TD,
					U4TD:  e.U4TD,
					P4TD:  e.P4TD,
					P1UT:  e.P1UT,
					U1UT:  e.U1UT,
					C1UT:  e.C1UT,
					U2UT:  e.U2UT,
					P2UT:  e.P2UT,
					MxUT:  e.MxUT,
					P3UT:  e.P3UT,
					U3UT:  e.U3UT,
					C2UT:  e.C2UT,
					U4UT:  e.U4UT,
					P4UT:  e.P4UT,
					LonP1: e.LonP1,
					LonU1: e.LonU1,
					LonC1: e.LonC1,
					LonU2: e.LonU2,
					LonP2: e.LonP2,
					LonMx: e.LonMx,
					LonP3: e.LonP3,
					LonU3: e.LonU3,
					LonC2: e.LonC2,
					LonU4: e.LonU4,
					LonP4: e.LonP4,
					LatP1: e.LatP1,
					LatU1: e.LatU1,
					LatC1: e.LatC1,
					LatU2: e.LatU2,
					LatP2: e.LatP2,
					LatMx: e.LatMx,
					LatP3: e.LatP3,
					LatU3: e.LatU3,
					LatC2: e.LatC2,
					LatU4: e.LatU4,
					LatP4: e.LatP4,
					AzmP1: e.AzmP1,
					AzmU1: e.AzmU1,
					AzmC1: e.AzmC1,
					AzmU2: e.AzmU2,
					AzmP2: e.AzmP2,
					AzmMx: e.AzmMx,
					AzmP3: e.AzmP3,
					AzmU3: e.AzmU3,
					AzmC2: e.AzmC2,
					AzmU4: e.AzmU4,
					AzmP4: e.AzmP4,
					AltP1: e.AltP1,
					AltU1: e.AltU1,
					AltC1: e.AltC1,
					AltU2: e.AltU2,
					AltP2: e.AltP2,
					AltMx: e.AltMx,
					AltP3: e.AltP3,
					AltU3: e.AltU3,
					AltC2: e.AltC2,
					AltU4: e.AltU4,
					AltP4: e.AltP4,

					// === PARAMETER & LAINNYA ===
					Magnitude:       e.Magnitude,
					DurasiTotalitas: e.DurasiTotalitas,
					Lebar:           e.Lebar,
					// Java: e.jenis() != null ? e.jenis() : "" (Jenis Go selalu string).
					Jenis:         e.Jenis,
					Besselian:     e.Besselian,
					SunEphemeris:  e.SunEphemeris,
					MoonEphemeris: e.MoonEphemeris,
				})
		}
	}

	return hasil
}

// SolarEclipseLocalRangeHijri: daftar gerhana Matahari lokal (hanya Ada == true) untuk rentang tahun Hijriah.
// tmZn tidak dipakai di Dart; timeScale tidak dipakai (TD & UT selalu diisi), dipertahankan sesuai Dart.
func (se *SolarEclipseService) SolarEclipseLocalRangeHijri(tahunAwalH, tahunAkhirH int, gLon, gLat, elev, pres, temp, tmZn float64, timeScale TimeScale) []SolarEclipseLocalSummary {
	// CATATAN: parameter timeScale tidak dipakai di Dart (TD & UT selalu diisi).
	hasil := []SolarEclipseLocalSummary{}

	for thn := tahunAwalH; thn <= tahunAkhirH; thn++ {
		for bln := 1; bln <= 12; bln++ {
			e := se.SolarEclipseLocal(bln, thn, gLon, gLat, elev, pres, temp, tmZn)

			if e == nil || !e.Ada {
				continue
			}

			hasil = append(hasil,
				SolarEclipseLocalSummary{
					TahunHijri: thn,
					BulanHijri: bln,

					U1TD:  e.U1TD,
					U2TD:  e.U2TD,
					MxTD:  e.MxTD,
					U3TD:  e.U3TD,
					U4TD:  e.U4TD,
					U1UT:  e.U1UT,
					U2UT:  e.U2UT,
					MxUT:  e.MxUT,
					U3UT:  e.U3UT,
					U4UT:  e.U4UT,
					AltU1: e.AltU1,
					AltU2: e.AltU2,
					AltMx: e.AltMx,
					AltU3: e.AltU3,
					AltU4: e.AltU4,
					AzmU1: e.AzmU1,
					AzmU2: e.AzmU2,
					AzmMx: e.AzmMx,
					AzmU3: e.AzmU3,
					AzmU4: e.AzmU4,

					// Parameter
					Magnitude:       e.Magnitude,
					Obscuration:     e.Obscuration,
					DurasiTotalitas: e.DurasiTotalitas,
					DurasiGerhana:   e.DurasiGerhana,

					// Ephemeris & Besselian
					SunEphemeris:  e.SunEphemeris,
					MoonEphemeris: e.MoonEphemeris,
					Besselian:     e.Besselian,

					Jenis: e.Jenis,
				})
		}
	}

	return hasil
}
