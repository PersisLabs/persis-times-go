package persistimes

import (
	"cmp"
	"math"
	"slices"
	"strings"
)

// ArahKiblatRRataRataKm: jari-jari rata-rata Bumi (km), IUGG R₁.
const ArahKiblatRRataRataKm = 6371.0088

// ArahKiblat: port ArahKiblat (persis_times/lib/src/core/qibla/arah_kiblat.dart). Arah & jarak kiblat (bola, koreksi
// elipsoid, Vincenty), bayangan kiblat harian, rashdul kiblat (Matahari & Bulan) dan antipoda Ka'bah. Nilai nol siap
// dipakai (var ak ArahKiblat).
//
// Field Sn/Mn bercache sehingga method memakai receiver pointer; satu nilai ArahKiblat tidak aman dipakai bersamaan
// dari beberapa goroutine.
type ArahKiblat struct {
	JulianDay     JulianDay
	DynamicalTime DynamicalTime
	Mf            MathFunction
	Sn            SunFunction
	Mn            MoonFunction
}

// arahKiblatDms: d + m/60 + s/3600 dihitung kiri-ke-kanan di float64 seperti Java (bukan konstanta tak bertipe Go
// yang presisinya tak terbatas).
func arahKiblatDms(d, m, s float64) float64 {
	return d + m/60.0 + s/3600.0
}

// ArahQiblatSpherical: azimut kiblat (derajat dari utara) dengan trigonometri bola.
func (ak *ArahKiblat) ArahQiblatSpherical(gLon, gLat float64) float64 {
	mf := ak.Mf
	gLatKabah := arahKiblatDms(21.0, 25.0, 21.02)
	gLonKabah := arahKiblatDms(39.0, 49.0, 34.27)

	a := 90.0 - gLat
	b := 90.0 - gLatKabah
	c := gLon - gLonKabah

	sB := math.Sin(mf.Rad(b)) * math.Sin(mf.Rad(c))
	cB := math.Cos(mf.Rad(b))*math.Sin(mf.Rad(a)) -
		math.Cos(mf.Rad(a))*math.Sin(mf.Rad(b))*math.Cos(mf.Rad(c))
	bB := mf.Deg(math.Atan2(sB, cB))
	azQ := mf.Mod(360.0-bB, 360.0)
	return azQ
}

// ArahQiblaWithEllipsoidCorrection: azimut kiblat dengan koreksi lintang geosentrik (elipsoid WGS84).
func (ak *ArahKiblat) ArahQiblaWithEllipsoidCorrection(gLon, gLat float64) float64 {
	mf := ak.Mf
	gLatKabah := arahKiblatDms(21.0, 25.0, 21.02)
	gLonKabah := arahKiblatDms(39.0, 49.0, 34.27)

	e := 0.0066943800229
	gLatKprime := mf.Deg(math.Atan((1 - e) * math.Tan(mf.Rad(gLatKabah))))
	gLatPprime := mf.Deg(math.Atan((1 - e) * math.Tan(mf.Rad(gLat))))

	a := 90.0 - gLatPprime
	b := 90.0 - gLatKprime
	c := gLon - gLonKabah

	sB := math.Sin(mf.Rad(b)) * math.Sin(mf.Rad(c))
	cB := math.Cos(mf.Rad(b))*math.Sin(mf.Rad(a)) -
		math.Cos(mf.Rad(a))*math.Sin(mf.Rad(b))*math.Cos(mf.Rad(c))
	bB := mf.Deg(math.Atan2(sB, cB))
	azQ := mf.Mod(360.0-bB, 360.0)
	return azQ
}

// ArahQiblaVincenty: formula invers Vincenty (WGS84). optResult: "PtoQ" (azimut tempat → Ka'bah, default), "QtoP"
// (Ka'bah → tempat), "Dist" (jarak meter). Default Dart: optResult "PtoQ".
func (ak *ArahKiblat) ArahQiblaVincenty(gLon, gLat float64, optResult string) float64 {
	mf := ak.Mf
	gLatKabah := arahKiblatDms(21, 25, 21.02)
	gLonKabah := arahKiblatDms(39, 49, 34.27)

	f := 1.0 / 298.257223563
	ae := 6378137.0
	be := 6356752.31424518

	u1 := math.Atan((1 - f) * math.Tan(mf.Rad(gLatKabah)))
	u2 := math.Atan((1 - f) * math.Tan(mf.Rad(gLat)))
	l0 := mf.Rad(gLon - gLonKabah)

	lambda := l0
	var lambda0, sigma, sAlpha, c2Alpha, c2SigmaM, cSigma, sSigma float64
	iterlimit := 0

	for {
		iterlimit++
		lambda0 = lambda
		cSigma = math.Sin(u1)*math.Sin(u2) + math.Cos(u1)*math.Cos(u2)*math.Cos(lambda)
		sSigma = math.Sqrt(
			math.Pow(math.Cos(u2)*math.Sin(lambda), 2.0) +
				math.Pow(math.Cos(u1)*math.Sin(u2)-math.Sin(u1)*math.Cos(u2)*math.Cos(lambda), 2.0))
		sigma = math.Atan2(sSigma, cSigma)
		sAlpha = (math.Cos(u1) * math.Cos(u2) * math.Sin(lambda)) / sSigma
		c2Alpha = 1.0 - math.Pow(sAlpha, 2.0)
		c2SigmaM = cSigma - (2.0*math.Sin(u1)*math.Sin(u2))/c2Alpha
		c := (f / 16.0) * c2Alpha * (4.0 + f*(4.0-3.0*c2Alpha))
		lambda = l0 +
			(1.0-c)*
				f*
				sAlpha*
				(sigma+c*sSigma*(c2SigmaM+c*cSigma*(-1.0+2.0*math.Pow(c2SigmaM, 2.0))))
		if !(math.Abs(lambda-lambda0) > 1e-12 && iterlimit < 100) {
			break
		}
	}

	alpha1 := math.Atan2(
		math.Cos(u2)*math.Sin(lambda),
		math.Cos(u1)*math.Sin(u2)-math.Sin(u1)*math.Cos(u2)*math.Cos(lambda))
	alpha2 := math.Atan2(
		math.Cos(u1)*math.Sin(lambda),
		-math.Sin(u1)*math.Cos(u2)+math.Cos(u1)*math.Sin(u2)*math.Cos(lambda))

	up2 := (c2Alpha * (math.Pow(ae, 2.0) - math.Pow(be, 2.0))) / math.Pow(be, 2.0)
	a := 1 + (up2/16384)*(4096+up2*(-768+up2*(320-175*up2)))
	b := (up2 / 1024) * (256 + up2*(-128+up2*(74-47*up2)))

	dSigma := b *
		sSigma *
		(c2SigmaM +
			0.25*
				b*
				(cSigma*(-1+2*math.Pow(c2SigmaM, 2.0))-
					(1.0/6)*b*c2SigmaM*(-3+4*math.Pow(sSigma, 2.0))*(-3+4*math.Pow(c2SigmaM, 2.0))))
	s := be * a * (sigma - dSigma)

	switch optResult {
	case "PtoQ":
		return mf.Mod(180+mf.Deg(alpha2), 360.0)
	case "QtoP":
		return mf.Mod(mf.Deg(alpha1), 360.0)
	case "Dist":
		return s
	default:
		return mf.Mod(180+mf.Deg(alpha2), 360.0)
	}
}

// JarakQiblatSpherical: jarak ke Ka'bah (km) dengan trigonometri bola.
func (ak *ArahKiblat) JarakQiblatSpherical(gLon, gLat float64) float64 {
	mf := ak.Mf
	gLonK := arahKiblatDms(39.0, 49.0, 34.27)
	gLatK := arahKiblatDms(21.0, 25.0, 21.02)

	d := mf.Deg(
		math.Acos(
			math.Sin(mf.Rad(gLat))*math.Sin(mf.Rad(gLatK)) +
				math.Cos(mf.Rad(gLat))*math.Cos(mf.Rad(gLatK))*math.Cos(mf.Rad(gLonK-gLon))))

	s := (6378.137 * d) / 57.2957795
	return s
}

// JarakQiblatSphericalRataRata: opsi koreksi, jarak ke Ka'bah (km) di bola dengan jari-jari radiusKm (default TS:
// ArahKiblatRRataRataKm, IUGG 6.371,0088 km). JarakQiblatSpherical memakai jari-jari ekuator 6.378,137 km sehingga
// ±0,1% lebih panjang.
func (ak *ArahKiblat) JarakQiblatSphericalRataRata(gLon, gLat, radiusKm float64) float64 {
	return (ak.JarakQiblatSpherical(gLon, gLat) * radiusKm) / 6378.137
}

// JarakQiblatEllipsoid: jarak ke Ka'bah (km) dengan koreksi elipsoid (metode Andoyer–Lambert).
func (ak *ArahKiblat) JarakQiblatEllipsoid(gLon, gLat float64) float64 {
	mf := ak.Mf
	pi2 := 3.14159265358979

	gLatK := arahKiblatDms(21.0, 25.0, 21.02)
	gLonK := arahKiblatDms(39.0, 49.0, 34.27)

	u := (gLatK + gLat) / 2.0
	g := (gLatK - gLat) / 2.0
	j := (gLonK - gLon) / 2.0

	m := math.Pow(math.Sin(mf.Rad(g)), 2.0)*math.Pow(math.Cos(mf.Rad(j)), 2.0) +
		math.Pow(math.Cos(mf.Rad(u)), 2.0)*math.Pow(math.Sin(mf.Rad(j)), 2.0)

	n := math.Pow(math.Cos(mf.Rad(g)), 2.0)*math.Pow(math.Cos(mf.Rad(j)), 2.0) +
		math.Pow(math.Sin(mf.Rad(u)), 2.0)*math.Pow(math.Sin(mf.Rad(j)), 2.0)

	w := math.Atan(math.Sqrt(m / n))
	p := math.Sqrt(m*n) / w

	d := mf.Deg((2 * w * 6378.137) / (180.0 / pi2))

	e1 := (3*p - 1) / (2 * n)
	e2 := (3*p + 1) / (2 * m)

	f := 1 / 298.25722

	s := d *
		(1 +
			f*e1*math.Pow(math.Sin(mf.Rad(u)), 2.0)*math.Pow(math.Cos(mf.Rad(g)), 2.0) -
			f*e2*math.Pow(math.Cos(mf.Rad(u)), 2.0)*math.Pow(math.Sin(mf.Rad(g)), 2.0))

	return s
}

// BayanganQiblatHarian: jam (desimal, waktu lokal) saat bayangan benda tegak searah kiblat. azQiblat: "spherical"
// (default) | "ellipsoid" | "vincenty". opt: 1 atau 2 (dua solusi). nil bila tidak terjadi pada hari itu atau opt
// tidak valid. Default Dart: azQiblat "spherical", opt 1.
func (ak *ArahKiblat) BayanganQiblatHarian(gLon, gLat float64, tglM, blnM, thnM int, tmZn float64,
	azQiblat string, opt int) *float64 {
	mf := ak.Mf
	var jd, jde, dm, e, azQ, b, p, ca, bq float64

	bq = 12.0

	for i := 1; i <= 3; i++ {
		jd = ak.JulianDay.Kmjd(float64(tglM), float64(blnM), float64(thnM), bq, tmZn)
		jde = jd + ak.DynamicalTime.DeltaT(jd)/86400.0
		dm = ak.Sn.SunGeocentricDeclination(jde, 0.0)
		e = ak.Sn.EquationOfTime(jde, 0.0)

		// Pilih metode azimut kiblat
		switch strings.ToLower(azQiblat) {
		case "ellipsoid":
			azQ = ak.ArahQiblaWithEllipsoidCorrection(gLon, gLat)
		case "vincenty":
			azQ = ak.ArahQiblaVincenty(gLon, gLat, "PtoQ")
		default: // spherical
			azQ = ak.ArahQiblatSpherical(gLon, gLat)
		}

		b = 90 - gLat

		// CATATAN Go: atan/cos/tan berargumen ≈ 90° memakai arahKiblatAtan/Cos/Tan (reduksi argumen presisi tinggi)
		// agar sama dengan libm Java/V8; lihat arah_kiblat_trig.go.
		p = mf.Deg(arahKiblatAtan(1 / (arahKiblatCos(mf.Rad(b)) * math.Tan(mf.Rad(azQ)))))

		// Guard: argumen acos harus dalam range [-1, 1]
		cosArg := math.Tan(mf.Rad(dm)) * arahKiblatTan(mf.Rad(b)) * arahKiblatCos(mf.Rad(p))

		// CATATAN: cosArg NaN lolos guard ini (perbandingan NaN selalu false) sehingga hasil bisa NaN — sama
		// dengan Dart.
		if cosArg < -1.0 || cosArg > 1.0 {
			return nil
		}

		ca = mf.Deg(math.Acos(cosArg))

		switch opt {
		case 1:
			bq = mf.Mod(-(p-ca)/15+(12-e)+(tmZn*15-gLon)/15, 24.0)
		case 2:
			bq = mf.Mod(-(p+ca)/15+(12-e)+(tmZn*15-gLon)/15, 24.0)
		default:
			return nil
		}
	}

	return Ptr(mf.Mod(bq, 24.0))
}

// RashdulQiblat: rashdul kiblat Matahari (Matahari di atas Ka'bah) pada tahun thnM. opt 1 = peristiwa pertama dalam
// setahun; 2 = peristiwa terakhir (lanjut ke bulan berikutnya setelah ditemukan).
func (ak *ArahKiblat) RashdulQiblat(thnM int, tmZn float64, opt int) QiblaEventResult {
	gLatK := arahKiblatDms(21.0, 25.0, 21.02)
	gLonK := arahKiblatDms(39.0, 49.0, 34.27)
	jdResult := ak.arahKiblatCariTransit(thnM, gLatK, gLonK, 12, opt)

	// CATATAN: deklinasi dihitung dengan JD (UT) tanpa ΔT, berbeda dengan pencarian di atas — sama dengan Dart.
	dm := ak.Sn.SunGeocentricDeclination(jdResult, 0.0)
	h := 90.0 - math.Abs(gLatK-dm)
	jamDes := parseFloat(ak.JulianDay.Jdkm(jdResult, tmZn, "JAM DES"))

	return QiblaEventResult{Jd: jdResult, JamDes: jamDes, Tinggi: h, Deklinasi: dm}
}

// AntipodaKabah: Matahari di titik antipoda Ka'bah (bayangan membelakangi kiblat) pada tahun thnM. opt sama dengan
// RashdulQiblat.
func (ak *ArahKiblat) AntipodaKabah(thnM int, tmZn float64, opt int) QiblaEventResult {
	gLatK := -arahKiblatDms(21.0, 25.0, 21.02)
	gLonK := arahKiblatDms(39.0, 49.0, 34.27)
	// Iterasi koreksi waktu transit & cari minimum lokal (event sebenarnya)
	jdResult := ak.arahKiblatCariTransit(thnM, gLatK, gLonK, 24, opt)

	dm := ak.Sn.SunGeocentricDeclination(jdResult, 0.0)
	h := -(90.0 - math.Abs(gLatK-dm))
	jamDes := parseFloat(ak.JulianDay.Jdkm(jdResult, tmZn, "JAM DES"))

	return QiblaEventResult{Jd: jdResult, JamDes: jamDes, Tinggi: h, Deklinasi: dm}
}

// arahKiblatCariTransit: loop pencarian bersama rashdulQiblat (jamTransit 12) dan antipodaKabah (jamTransit 24) di
// Java/Dart (dua salinan kode identik kecuali konstanta 12/24 dan lintang). Urutan operasi dipertahankan.
func (ak *ArahKiblat) arahKiblatCariTransit(thnM int, gLatK, gLonK, jamTransit float64, opt int) float64 {
	julianDay := ak.JulianDay
	dynamicalTime := ak.DynamicalTime
	sn := &ak.Sn
	tmZnK := 3.0

	trs1 := jamTransit
	trs2 := jamTransit
	trs3 := jamTransit
	jdResult := 0.0

	thn := float64(thnM)
bulanLoop:
	for n := 1; n <= 12; n++ {
		bln := float64(n)
		for i := 1; i <= 31; i++ {
			for z := 1; z <= 3; z++ {
				jd01 := julianDay.Kmjd(float64(i), bln, thn, trs1, tmZnK)
				jde1 := jd01 + dynamicalTime.DeltaT(jd01)/86400.0
				eoT1 := sn.EquationOfTime(jde1, 0.0)
				trs1 = jamTransit - eoT1 - (gLonK-tmZnK*15)/15

				jd02 := julianDay.Kmjd(float64(i+1), bln, thn, trs2, tmZnK)
				jde2 := jd02 + dynamicalTime.DeltaT(jd02)/86400.0
				eoT2 := sn.EquationOfTime(jde2, 0.0)
				trs2 = jamTransit - eoT2 - (gLonK-tmZnK*15)/15

				jd03 := julianDay.Kmjd(float64(i+2), bln, thn, trs3, tmZnK)
				jde3 := jd03 + dynamicalTime.DeltaT(jd03)/86400.0
				eoT3 := sn.EquationOfTime(jde3, 0.0)
				trs3 = jamTransit - eoT3 - (gLonK-tmZnK*15)/15
			}

			jd1 := julianDay.Kmjd(float64(i), bln, thn, trs1, tmZnK)
			jd2 := julianDay.Kmjd(float64(i+1), bln, thn, trs2, tmZnK)
			jd3 := julianDay.Kmjd(float64(i+2), bln, thn, trs3, tmZnK)

			dS01 := sn.SunGeocentricDeclination(jd1+dynamicalTime.DeltaT(jd1)/86400.0, 0.0)
			dS02 := sn.SunGeocentricDeclination(jd2+dynamicalTime.DeltaT(jd2)/86400.0, 0.0)
			dS03 := sn.SunGeocentricDeclination(jd3+dynamicalTime.DeltaT(jd3)/86400.0, 0.0)

			dlt1 := math.Abs(gLatK - dS01)
			dlt2 := math.Abs(gLatK - dS02)
			dlt3 := math.Abs(gLatK - dS03)

			if dlt1 > dlt2 && dlt2 < dlt3 {
				jdResult = jd2

				if opt == 1 {
					break bulanLoop
				} else if opt == 2 {
					continue bulanLoop
				}
			}
		}
	}
	return jdResult
}

// RashdulQiblatBulan: rashdul kiblat Bulan sepanjang tahun: hari-hari ketika deklinasi Bulan saat transit di Makkah
// berselisih ≤ 0,5° dari lintang Ka'bah. Identik dengan Dart (kulminasi bawah); lihat RashdulQiblatBulanDengan.
func (ak *ArahKiblat) RashdulQiblatBulan(tahun int, tmZn float64) []QiblaEventResult {
	return ak.RashdulQiblatBulanDengan(tahun, tmZn, false)
}

// RashdulQiblatBulanDengan: rashdul kiblat Bulan: Bulan berkulminasi di Makkah dengan deklinasi ≤ 0,5° dari lintang
// Ka'bah.
//
// koreksi false (identik dengan Dart): jdTransit kurang 0,5 hari, sehingga waktu dan deklinasi diambil 12 jam terlalu
// awal (sudut waktu Bulan di Makkah ±180°, kulminasi bawah). koreksi true mencari kulminasi atas langsung dari sudut
// waktu Bulan (iterasi Newton), satu kejadian per kulminasi dalam tahun itu.
func (ak *ArahKiblat) RashdulQiblatBulanDengan(tahun int, tmZn float64, koreksi bool) []QiblaEventResult {
	if koreksi {
		return ak.rashdulQiblatBulanKoreksi(tahun, tmZn)
	}
	latK := arahKiblatDms(21.0, 25.0, 21.02)
	lonK := arahKiblatDms(39.0, 49.0, 34.27)
	tzK := 3.0

	results := []QiblaEventResult{}

	// CATATAN: selalu 366 hari (tahun non-kabisat ikut 1 Jan tahun berikutnya) — sama dengan Dart.
	for i := 1; i <= 366; i++ {
		jd := ak.JulianDay.Kmjd(float64(i), 1, float64(tahun), 0, tzK)

		jde := jd + ak.DynamicalTime.DeltaT(jd)/86400.0

		// HARUS dari JDE (sesuai VB)
		tgl := atoi(ak.JulianDay.Jdkm(jde, 0, "TGLM"))
		bln := atoi(ak.JulianDay.Jdkm(jde, 0, "BLNM"))
		thn := atoi(ak.JulianDay.Jdkm(jde, 0, "THNM"))

		// TRANSIT
		trs := ak.Mn.MoonTransitRiseSet(tgl, bln, thn, lonK, latK, 10, tzK, "TRANSIT", 3)

		jdTransit := math.Floor(jd) + 0.5 - 0.5 + (trs-tzK)/24.0

		// PENTING: DeltaT pakai jd (bukan jdTransit)
		dm := ak.Mn.MoonGeocentricDeclination(jdTransit+ak.DynamicalTime.DeltaT(jd)/86400.0, 0.0)

		selisih := math.Abs(dm - latK)

		// FILTER seperti VB
		if selisih <= 0.5 {
			tinggi := 90.0 - selisih

			jamDes := parseFloat(ak.JulianDay.Jdkm(jdTransit, tmZn, "JAM DES"))

			results = append(results, QiblaEventResult{Jd: jdTransit, JamDes: jamDes, Tinggi: tinggi, Deklinasi: dm})
		}
	}

	return results
}

// rashdulQiblatBulanKoreksi: kulminasi atas Bulan di Makkah sepanjang tahun (UT) yang deklinasinya ≤ 0,5° dari
// lintang Ka'bah.
func (ak *ArahKiblat) rashdulQiblatBulanKoreksi(tahun int, tmZn float64) []QiblaEventResult {
	latK := arahKiblatDms(21.0, 25.0, 21.02)
	lonK := arahKiblatDms(39.0, 49.0, 34.27)
	lhaRate := 347.81 // laju rata-rata sudut waktu Bulan (°/hari)
	lha := func(jd float64) float64 {
		v := ak.Mn.MoonGeocentricGreenwichHourAngle(jd, ak.DynamicalTime.DeltaT(jd)) + lonK
		return math.Mod(math.Mod(v+180, 360)+360, 360) - 180
	}

	start := ak.JulianDay.Kmjd(1, 1, float64(tahun), 0, 0)
	end := ak.JulianDay.Kmjd(1, 1, float64(tahun+1), 0, 0)
	results := []QiblaEventResult{}
	// Langkah 1 hari < 1 hari Bulan (24j 50m), jadi tidak ada kulminasi yang terlewat; duplikat dibuang.
	for jd0 := start; jd0 < end; jd0++ {
		jd := jd0 - lha(jd0)/lhaRate
		for range 4 {
			jd -= lha(jd) / lhaRate
		}
		if jd < start || jd >= end || slices.ContainsFunc(results, func(e QiblaEventResult) bool {
			return math.Abs(e.Jd-jd) < 0.5
		}) {
			continue
		}
		dm := ak.Mn.MoonGeocentricDeclination(jd, ak.DynamicalTime.DeltaT(jd))
		selisih := math.Abs(dm - latK)
		if selisih <= 0.5 {
			jamDes := parseFloat(ak.JulianDay.Jdkm(jd, tmZn, "JAM DES"))
			results = append(results, QiblaEventResult{Jd: jd, JamDes: jamDes, Tinggi: 90.0 - selisih, Deklinasi: dm})
		}
	}
	slices.SortStableFunc(results, func(a, b QiblaEventResult) int { return cmp.Compare(a.Jd, b.Jd) })
	return results
}
