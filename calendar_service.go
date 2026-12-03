package persistimes

import (
	"math"
	"slices"
	"strconv"
)

// CalendarService: port CalendarService (persis_times/lib/src/service/calendar_service.dart).
//
// Abq* mengembalikan JD (pukul 00 lokal → dibulatkan ke atas) awal bulan Hijriah; ServiceKalenderHijriah*
// mengonversi tanggal Masehi → string "<Hari, tgl Bulan tahun> M | <tgl> <Bulan Hijriah> <tahun> H".
//
// Nilai nol siap dipakai. Field Sn/Mo/Ml/Mb/Md menyimpan cache, jadi method memakai receiver pointer dan satu nilai
// CalendarService tidak aman dipakai bersamaan dari beberapa goroutine.
type CalendarService struct {
	JulDay JulianDay
	DyTme  DynamicalTime
	Sn     SunFunction
	Mf     MathFunction
	Ml     MoonLongitude
	Mb     MoonLatitude
	Md     MoonDistance
	Mo     MoonFunction
}

// calendarServiceNamaBulanHijriah: ejaan CalendarService Dart ("Syawwal", beda dari NamaBulanHijriah "Syawal").
var calendarServiceNamaBulanHijriah = [12]string{
	"Al-Muharram",
	"Shafar",
	"Rabiul Awwal",
	"Rabiul Akhir",
	"Jumadal Ula",
	"Jumadal Akhirah",
	"Rajab",
	"Syaban",
	"Ramadhan",
	"Syawwal",
	"Zulqadah",
	"Zulhijjah",
}

// NamaBulanHijriah: nama bulan Hijriah versi CalendarService (Java: field namaBulanHijriah). Salinan baru setiap
// pemanggilan.
func (c *CalendarService) NamaBulanHijriah() []string {
	return slices.Clone(calendarServiceNamaBulanHijriah[:])
}

// calendarServiceDms: d + m/60 + s/3600 dihitung di float64 kiri-ke-kanan seperti Java (konstanta tak bertipe Go
// dihitung presisi tak terbatas dan bisa beda 1 ULP).
func calendarServiceDms(d, m, s float64) float64 {
	return d + m/60 + s/3600
}

// AbqMabims: hisab awal bulan Hijriah menurut MABIMS (tinggi ≥ 3°, elongasi ≥ 6,4°) di 6 titik Indonesia.
func (c *CalendarService) AbqMabims(blnH, thnH int) float64 {
	lokasi := []Lokasi{
		// A. Empat titik paling barat (utara–selatan)
		{calendarServiceDms(5, 54.0, 26.32), calendarServiceDms(95, 13.0, 1.01), 7},   // 1. Sabang, Banda Aceh
		{-calendarServiceDms(5, 22.0, 28.8), calendarServiceDms(102, 13.0, 54.86), 7}, // 2. Enggano, Bengkulu Utara
		{calendarServiceDms(4, 47.0, 45.14), calendarServiceDms(108, 1.0, 16.46), 7},  // 3. Natuna, Kepulauan Riau
		{-calendarServiceDms(7, 4.0, 26.1), calendarServiceDms(106, 31.0, 53.71), 7},  // 4. Cibeas, Jawa Barat
		// B. Poros tengah (selatan–utara)
		{-calendarServiceDms(8, 50.0, 59.7), calendarServiceDms(115, 9.0, 41.73), 8}, // 5. Pecatu, Bali
		{calendarServiceDms(4, 9.0, 9.62), calendarServiceDms(117, 42.0, 3.47), 8},   // 6. Sebatik, Kalimantan Utara
	}

	// Dart membuat instance lokal baru (membayangi field); hasilnya sama.
	var sn SunFunction
	var mo MoonFunction

	jdNM := mo.GeocentricConjunction(blnH, thnH, 0.0, "Ijtimak")
	delT := c.DyTme.DeltaT(jdNM)
	jdNM2 := mo.GeocentricConjunction(blnH, thnH, delT, "Ijtimak")

	irMabims := 2 // default, diganti bila syarat terpenuhi
	jdGSBase := sn.JdGhurubSyams(jdNM2, lokasi[0].GLat, lokasi[0].GLon, 10.0, lokasi[0].TmZn)
	tmZnBase := lokasi[0].TmZn

	for _, loc := range lokasi {
		jdGS := sn.JdGhurubSyams(jdNM2, loc.GLat, loc.GLon, 10.0, loc.TmZn)
		tHlal00 := mo.MoonTopocentricAltitude(jdGS, delT, loc.GLon, loc.GLat, 10.0, 1010.0, 10.0, "htoc")
		elong00 := mo.MoonSunGeocentricElongation(jdGS, delT)

		if elong00 >= 6.4 && tHlal00 >= 3 {
			irMabims = 1
			jdGSBase = jdGS // pakai ghurub lokasi yang memenuhi syarat
			tmZnBase = loc.TmZn
			break
		}
	}

	jdAbqMabims := c.Mf.Floor(jdGSBase+0.5+tmZnBase/24.0) - 0.5 + tmZnBase/24.0 + float64(irMabims)

	return math.Ceil(jdAbqMabims)
}

// AbqWujudulHilal: hisab awal bulan Hijriah menurut Wujudul Hilal (Yogyakarta).
func (c *CalendarService) AbqWujudulHilal(blnH, thnH int) float64 {
	gLon := calendarServiceDms(110, 21.0, 0)
	gLat := -calendarServiceDms(7, 48.0, 0)
	tmZn := 7.0
	elev := 30.0

	jdNM := c.Mo.GeocentricConjunction(blnH, thnH, 0.0, "Ijtimak")
	delT := c.DyTme.DeltaT(jdNM)
	jdNM2 := c.Mo.GeocentricConjunction(blnH, thnH, delT, "Ijtimak")

	jdGS := c.Sn.JdGhurubSyams(jdNM2, gLat, gLon, elev, tmZn)
	// CATATAN: ghurub memakai elev 30 m, tetapi tinggi hilal memakai elev 10 m (sesuai Dart).
	tHlal00 := c.Mo.MoonTopocentricAltitude(jdGS, delT, gLon, gLat, 10.0, 1010.0, 10.0, "htou")

	wh := 2

	if tHlal00 > 0 && jdNM2 < jdGS {
		wh = 1
	}

	jdAbqWH := c.Mf.Floor(jdGS+0.5+tmZn/24.0) - 0.5 + tmZn/24.0 + float64(wh)

	return math.Ceil(jdAbqWH)
}

// AbqUmmulQura: hisab awal bulan Hijriah menurut kalender Ummul Qura (Makkah: Bulan terbenam setelah Matahari).
func (c *CalendarService) AbqUmmulQura(blnH, thnH int) float64 {
	gLon := calendarServiceDms(39, 49.0, 34.27)
	gLat := calendarServiceDms(21, 25.0, 21.02)
	tmZn := 3.0
	elev := 304.0

	jdNM := c.Mo.GeocentricConjunction(blnH, thnH, 0.0, "Ijtimak")
	delT := c.DyTme.DeltaT(jdNM)
	jdNM2 := c.Mo.GeocentricConjunction(blnH, thnH, delT, "Ijtimak")
	jdGS := c.Sn.JdGhurubSyams(jdNM2, gLat, gLon, elev, tmZn)

	tglM := atoi(c.JulDay.Jdkm(jdGS, tmZn, "TGLM")) // tanggal LCT
	blnM := atoi(c.JulDay.Jdkm(jdGS, tmZn, "BLNM")) // bulan LCT
	thnM := atoi(c.JulDay.Jdkm(jdGS, tmZn, "THNM")) // tahun LCT

	moonSet := c.Mo.MoonTransitRiseSet(tglM, blnM, thnM, gLon, gLat, elev, tmZn, "SET", 2)

	sunSet := parseFloat(c.JulDay.Jdkm(jdGS, tmZn, "JAMDES"))

	// CATATAN: bila Bulan tidak terbenam, moonTransitRiseSet = 0 → dianggap "terbenam sebelum Matahari".
	uQ := 2
	if moonSet > sunSet && jdNM2 < jdGS {
		uQ = 1
	}

	jdAbqUQ := c.Mf.Floor(jdGS+0.5+tmZn/24.0) - 0.5 + tmZn/24.0 + float64(uQ)

	return math.Ceil(jdAbqUQ)
}

// calendarServiceLokasiTurki: titik acuan Turki/KHGT (urutan dipakai: berhenti pada titik pertama yang memenuhi).
var calendarServiceLokasiTurki = [...]Lokasi2{
	{65, -166.7, -9},
	{54.47, -164.91, -9},
	{60, -139.6304, -9},
	{55.9182, -133.8442, -8},
	{50, -127.45, -8},
	{47, -124.21, -8},
	{34, -118.92, -8},
	{33, -117.33, -8},
	{20, -105.5555, -6},
	{14, -91.557, -6},
	{13, -87.62, -6},
	{9, -83.65, -6},
	{7.25, -80.9333, -5},
	{7, -77.692, -5},
	{3, -77.674, -5},
	{0, -80.1, -5},
	{-3, -79.83, -5},
	{-8, -79.235, -5},
	{-16, -74.0254, -4},
	{-24, -70.5235, -4},
	{-32, -71.5397, -4},
	{-40, -73.726, -4},
	{-44, -73.2683, -3},
	{-49, -75.6755, -3},
	{-55.9385, -67.2877, -3},
}

// AbqTurki: hisab awal bulan Hijriah menurut Turki/KHGT (tinggi ≥ 5°, elongasi ≥ 8° sebelum 00 UT).
func (c *CalendarService) AbqTurki(blnH, thnH int) float64 {
	// 1. Ijtimak
	jdNM := c.Mo.GeocentricConjunction(blnH, thnH, 0.0, "Ijtimak") // UT
	dT := c.DyTme.DeltaT(jdNM)
	jdNM2 := c.Mo.GeocentricConjunction(blnH, thnH, dT, "Ijtimak") // UT + ΔT

	// 2. Batas 00 UT hari berikutnya
	jd0UTNextDay := math.Floor(jdNM2+0.5) - 0.5 + 1.0

	// 3. Loop lokasi
	irTurki := 2
	isBefore00UT := false
	isAfter00UT := false

	for _, loc := range calendarServiceLokasiTurki {
		// CATATAN: ghurub dihitung dari jdNM (tanpa ΔT), bukan jdNM2 — sesuai Dart.
		jdGS := c.Sn.JdGhurubSyams2(jdNM, loc.GLat, loc.GLon, 0, loc.TmZn)
		tHlal := c.Mo.MoonGeocentricAltitude(jdGS, dT, loc.GLon, loc.GLat)
		elong := c.Mo.MoonSunGeocentricElongation(jdGS, dT)

		if elong >= 8 && tHlal >= 5 {
			if jdGS < jd0UTNextDay {
				// Terpenuhi sebelum 00 UT → langsung keluar
				isBefore00UT = true
				irTurki = 1
				break
			}
			// Terpenuhi setelah 00 UT → catat, lanjut loop
			isAfter00UT = true
		}
	}

	// 4. Cadangan: cek fajar New Zealand
	if !isBefore00UT && isAfter00UT {
		jdFP := math.Floor(jdNM2+0.5) - 0.5 + 17.0/24.0

		lonNZ := calendarServiceDms(174, 48, 0) // 174.8°
		latNZ := -calendarServiceDms(41, 19, 0) // -41.317°
		tzNZ := 12.0

		kwd := (lonNZ - tzNZ*15) / 15.0

		dek := c.Sn.SunGeocentricDeclination(jdFP, 0)
		eqt := c.Sn.EquationOfTime(jdFP, 0)

		hmF := -18.0

		mf := c.Mf
		hAm := mf.Deg(
			math.Acos(
				(math.Sin(mf.Rad(hmF)) - math.Sin(mf.Rad(latNZ))*math.Sin(mf.Rad(dek))) /
					(math.Cos(mf.Rad(latNZ)) * math.Cos(mf.Rad(dek)))))

		awf := 12.0 - eqt - hAm/15.0 - kwd

		awfUTC := mf.Mod(awf-12.0, 24.0)

		jdFUTC := math.Floor(jdNM2+0.5) - 0.5 + awfUTC/24.0

		if jdNM2 < jdFUTC {
			irTurki = 1
		} else {
			irTurki = 2
		}
	}

	// 5. ABQ akhir
	abq := math.Floor(jdNM2+0.5) + float64(irTurki)

	return abq
}

// ServiceKalenderHijriahMABIMS: Masehi → Hijriah menurut kriteria MABIMS.
func (c *CalendarService) ServiceKalenderHijriahMABIMS(tglM, blnM, thnM int) string {
	return c.serviceKalender(tglM, blnM, thnM, c.AbqMabims)
}

// ServiceKalenderHijriahWH: Masehi → Hijriah menurut Wujudul Hilal.
func (c *CalendarService) ServiceKalenderHijriahWH(tglM, blnM, thnM int) string {
	return c.serviceKalender(tglM, blnM, thnM, c.AbqWujudulHilal)
}

// ServiceKalenderHijriahUQ: Masehi → Hijriah menurut Ummul Qura.
func (c *CalendarService) ServiceKalenderHijriahUQ(tglM, blnM, thnM int) string {
	return c.serviceKalender(tglM, blnM, thnM, c.AbqUmmulQura)
}

// ServiceKalenderHijriahTURKI: Masehi → Hijriah menurut Turki/KHGT.
func (c *CalendarService) ServiceKalenderHijriahTURKI(tglM, blnM, thnM int) string {
	return c.serviceKalender(tglM, blnM, thnM, c.AbqTurki)
}

// serviceKalender: badan bersama keempat ServiceKalenderHijriah* (di Dart ditulis berulang, identik kecuali fungsi
// abq* yang dipakai).
//
// CATATAN Go: Dart/Java memanggil abq* lewat instance global `ab`; di sini lewat receiver yang sama supaya tidak ada
// state global bercache yang dibagi antar-goroutine. Cache hanya menyimpan hasil terakhir per jde, jadi nilainya sama.
func (c *CalendarService) serviceKalender(tglM, blnM, thnM int, abq func(blnH, thnH int) float64) string {
	jd := c.JulDay.Kmjd(float64(tglM), float64(blnM), float64(thnM), 0, 0)
	jdTarget := calendarServiceJdToCJDN(jd)

	thnH := c.JulDay.CjdnKeHijriah(calendarServiceJdToCJDN(jd)).Tahun

	abqList := make([]float64, 0, 15)

	// Buffer di awal dan akhir agar semua tanggal ter-cover
	abqList = append(abqList, abq(12, thnH-1)) // Zulhijjah tahun lalu

	for blnH := 1; blnH <= 12; blnH++ {
		abqList = append(abqList, abq(blnH, thnH))
	}

	abqList = append(abqList, abq(1, thnH+1)) // Muharram tahun depan
	abqList = append(abqList, abq(2, thnH+1)) // Safar tahun depan (batas akhir)

	// Loop hari dari tiap ABQ ke ABQ berikutnya
	for i := 0; i < len(abqList)-1; i++ {
		cjdnStart := calendarServiceJdToCJDN(abqList[i])
		cjdnEnd := calendarServiceJdToCJDN(abqList[i+1])

		// Pemetaan indeks ke bulan/tahun Hijriah
		var blnH int
		switch i {
		case 0:
			blnH = 12
		case 13:
			blnH = 1
		case 14:
			blnH = 2
		default:
			blnH = i
		}
		var thnHij int
		switch {
		case i == 0:
			thnHij = thnH - 1
		case i >= 13:
			thnHij = thnH + 1
		default:
			thnHij = thnH
		}

		namaBlnH := calendarServiceNamaBulanHijriah[blnH-1]

		nomorUrut := 1
		for cjdn := cjdnStart; cjdn < cjdnEnd; cjdn++ {
			if cjdn == jdTarget {
				return c.JulDay.Jdkm(calendarServiceCjdnToJD(cjdn), 0, "") + " M | " + strconv.Itoa(nomorUrut) + " " +
					namaBlnH + " " + strconv.Itoa(thnHij) + " H"
			}
			nomorUrut++
		}
	}

	return "Tidak ditemukan"
}

// calendarServiceJdToCJDN: JD → CJDN (Chronological Julian Day Number, hari kalender tengah malam–tengah malam).
func calendarServiceJdToCJDN(jd float64) float64 {
	return math.Floor(jd + 0.5)
}

// calendarServiceCjdnToJD: CJDN → JD (untuk tampilan).
func calendarServiceCjdnToJD(cjdn float64) float64 {
	return cjdn - 0.5
}
