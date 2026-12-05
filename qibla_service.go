package persistimes

// QiblaService: port QiblaService (persis_times/lib/src/service/qibla_service.dart). Parameter bernama Dart / objek
// opsi TS menjadi parameter posisional (urutan = urutan field TS). Nilai nol siap dipakai (var qs QiblaService).
//
// Menyimpan ArahKiblat (bercache) sehingga method memakai receiver pointer; satu nilai QiblaService tidak aman
// dipakai bersamaan dari beberapa goroutine.
type QiblaService struct {
	aq ArahKiblat
	jd JulianDay
}

// QiblaRangeItem: satu baris QiblaService.GetQiblaRange (Dart: Map<String, dynamic>).
type QiblaRangeItem struct {
	Jd        float64  `json:"jd"`
	Bayangan1 *float64 `json:"bayangan1"`
	Bayangan2 *float64 `json:"bayangan2"`
}

// RashdulRangeItem: satu baris QiblaService.GetRashdulRange (Dart: Map<String, dynamic>).
type RashdulRangeItem struct {
	Tahun    int              `json:"tahun"`
	Rashdul1 QiblaEventResult `json:"rashdul1"`
	Rashdul2 QiblaEventResult `json:"rashdul2"`
}

// AntipodaRangeItem: satu baris QiblaService.GetAntipodaRange (Dart: Map<String, dynamic>).
type AntipodaRangeItem struct {
	Tahun     int              `json:"tahun"`
	Antipoda1 QiblaEventResult `json:"antipoda1"`
	Antipoda2 QiblaEventResult `json:"antipoda2"`
}

// GetQibla: arah, jarak, bayangan kiblat harian, rashdul kiblat & antipoda untuk satu tanggal/lokasi.
// Default Dart: azQiblat "spherical".
func (qs *QiblaService) GetQibla(tglM, blnM, thnM int, gLon, gLat, tmZn float64, azQiblat string) QiblaResult {
	aq := &qs.aq
	return QiblaResult{
		ArahSpherical:    aq.ArahQiblatSpherical(gLon, gLat),
		ArahEllipsoid:    aq.ArahQiblaWithEllipsoidCorrection(gLon, gLat),
		ArahVincenty:     aq.ArahQiblaVincenty(gLon, gLat, "PtoQ"),
		JarakSphericalKm: aq.JarakQiblatSpherical(gLon, gLat),
		JarakEllipsoidKm: aq.JarakQiblatEllipsoid(gLon, gLat),
		JarakVincentyKm:  aq.ArahQiblaVincenty(gLon, gLat, "Dist") / 1000.0,
		Bayangan1:        aq.BayanganQiblatHarian(gLon, gLat, tglM, blnM, thnM, tmZn, azQiblat, 1),
		Bayangan2:        aq.BayanganQiblatHarian(gLon, gLat, tglM, blnM, thnM, tmZn, azQiblat, 2),
		Rashdul1:         aq.RashdulQiblat(thnM, tmZn, 1),
		Rashdul2:         aq.RashdulQiblat(thnM, tmZn, 2),
		Antipoda1:        aq.AntipodaKabah(thnM, tmZn, 1),
		Antipoda2:        aq.AntipodaKabah(thnM, tmZn, 2),
	}
}

// GetQiblaRange: bayangan kiblat harian untuk rentang tanggal (inklusif). Default Dart: azQiblat "spherical".
func (qs *QiblaService) GetQiblaRange(tglAwal, blnAwal, thnAwal, tglAkhir, blnAkhir, thnAkhir int,
	gLon, gLat, tmZn float64, azQiblat string) []QiblaRangeItem {
	results := []QiblaRangeItem{}

	jdStart := qs.jd.Kmjd(float64(tglAwal), float64(blnAwal), float64(thnAwal), 12.0, tmZn)
	jdEnd := qs.jd.Kmjd(float64(tglAkhir), float64(blnAkhir), float64(thnAkhir), 12.0, tmZn)

	for jd := jdStart; jd <= jdEnd; jd += 1.0 {
		tgl := atoi(qs.jd.Jdkm(jd, tmZn, "TGL"))
		bln := atoi(qs.jd.Jdkm(jd, tmZn, "BLN"))
		thn := atoi(qs.jd.Jdkm(jd, tmZn, "THN"))

		bayangan1 := qs.aq.BayanganQiblatHarian(gLon, gLat, tgl, bln, thn, tmZn, azQiblat, 1)
		bayangan2 := qs.aq.BayanganQiblatHarian(gLon, gLat, tgl, bln, thn, tmZn, azQiblat, 2)

		results = append(results, QiblaRangeItem{Jd: jd, Bayangan1: bayangan1, Bayangan2: bayangan2})
	}

	return results
}

// GetRashdulRange: rashdul kiblat Matahari (dua peristiwa) per tahun dalam rentang.
func (qs *QiblaService) GetRashdulRange(tahunAwal, tahunAkhir int, tmZn float64) []RashdulRangeItem {
	results := []RashdulRangeItem{}

	for tahun := tahunAwal; tahun <= tahunAkhir; tahun++ {
		rashdul1 := qs.aq.RashdulQiblat(tahun, tmZn, 1)
		rashdul2 := qs.aq.RashdulQiblat(tahun, tmZn, 2)

		results = append(results, RashdulRangeItem{Tahun: tahun, Rashdul1: rashdul1, Rashdul2: rashdul2})
	}

	return results
}

// GetAntipodaRange: antipoda Ka'bah (dua peristiwa) per tahun dalam rentang.
func (qs *QiblaService) GetAntipodaRange(tahunAwal, tahunAkhir int, tmZn float64) []AntipodaRangeItem {
	results := []AntipodaRangeItem{}

	for tahun := tahunAwal; tahun <= tahunAkhir; tahun++ {
		antipoda1 := qs.aq.AntipodaKabah(tahun, tmZn, 1)
		antipoda2 := qs.aq.AntipodaKabah(tahun, tmZn, 2)

		results = append(results, AntipodaRangeItem{Tahun: tahun, Antipoda1: antipoda1, Antipoda2: antipoda2})
	}

	return results
}

// RASHDUL QIBLAT DENGAN BULAN PER-RANGE

// GetRashdulBulanRange: rashdul kiblat Bulan per tahun dalam rentang (identik dengan Dart).
func (qs *QiblaService) GetRashdulBulanRange(tahunAwal, tahunAkhir int, tmZn float64) QiblaMoonYearlyResult {
	return qs.GetRashdulBulanRangeDengan(tahunAwal, tahunAkhir, tmZn, false)
}

// GetRashdulBulanRangeDengan: seperti GetRashdulBulanRange; koreksi true = kulminasi atas (lihat
// ArahKiblat.RashdulQiblatBulanDengan), false = identik dengan Dart.
func (qs *QiblaService) GetRashdulBulanRangeDengan(tahunAwal, tahunAkhir int, tmZn float64,
	koreksi bool) QiblaMoonYearlyResult {
	results := []QiblaMoonYearlyEvent{}

	for tahun := tahunAwal; tahun <= tahunAkhir; tahun++ {
		events := qs.aq.RashdulQiblatBulanDengan(tahun, tmZn, koreksi)

		results = append(results, QiblaMoonYearlyEvent{Tahun: tahun, Events: events})
	}

	return QiblaMoonYearlyResult{Data: results}
}
