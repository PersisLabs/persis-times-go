package persistimes

import (
	"math"
	"sync"
)

// MoonLongitude: port MoonLongitude (Dart). Bujur geosentrik Bulan ELP/MPP02. Nilai nol siap dipakai.
//
// Seperti Java/Dart, struct ini menyimpan cache 1-slot (jde, opt) sehingga method-nya memakai receiver pointer dan
// satu nilai tidak aman dipakai bersamaan dari beberapa goroutine; buat satu nilai per goroutine.
type MoonLongitude struct {
	Mf        MathFunction
	Nt        NutationAndObliquity
	JulianDay JulianDay

	// ═══════════════════════════════════════════════════════════════
	// ── CACHE ─────────────────────────────────────────────────────
	// Key cache HARUS menyertakan (jd, deltaT, opt) karena:
	// - jde = jd + deltaT/86400 menentukan nilai L0..L3
	// - opt ("True"/"Appa"/dst) menentukan POST-PROCESSING (nutasi,
	//   aberasi) yang diterapkan ke L0..L3, sehingga hasil akhir
	//   berbeda walau jde sama.
	// Karena computeEphemeris memanggil dengan opt="Appa" berulang
	// untuk jd yang sama, cache 1-slot berbasis (jde, opt) sudah
	// cukup efektif.
	// ═══════════════════════════════════════════════════════════════
	cacheJde    float64
	cacheOpt    string
	cacheResult *float64
}

// moonLongitudeData: tabel MoonLongitude (Java: field static dimuat saat class-init). Di Go dimuat malas pada pemakaian
// pertama lewat moonLongitudeTables supaya import paket tidak langsung memuat data; aman lintas goroutine.
type moonLongitudeData struct {
	l001, l002, l003, l004, l005, l006, l007, l008, l009, l010, l011, l012, l013, l101, l201, l301 [][]float64
}

var moonLongitudeTables = sync.OnceValue(func() *moonLongitudeData {
	return &moonLongitudeData{
		l001: dataTable("MoonDataL001", "elpMpp02MtL0"),
		l002: dataTable("MoonDataL002", "elpMpp02MtL0"),
		l003: dataTable("MoonDataL003", "elpMpp02MtL0"),
		l004: dataTable("MoonDataL004", "elpMpp02MtL0"),
		l005: dataTable("MoonDataL005", "elpMpp02MtL0"),
		l006: dataTable("MoonDataL006", "elpMpp02MtL0"),
		l007: dataTable("MoonDataL007", "elpMpp02MtL0"),
		l008: dataTable("MoonDataL008", "elpMpp02MtL0"),
		l009: dataTable("MoonDataL009", "elpMpp02MtL0"),
		l010: dataTable("MoonDataL010", "elpMpp02MtL0"),
		l011: dataTable("MoonDataL011", "elpMpp02MtL0"),
		l012: dataTable("MoonDataL012", "elpMpp02MtL0"),
		l013: dataTable("MoonDataL013", "elpMpp02MtL0"),
		l101: dataTable("MoonDataL101", "elpMpp02MtL1"),
		l201: dataTable("MoonDataL201", "elpMpp02MtL2"),
		l301: dataTable("MoonDataL301", "elpMpp02MtL3"),
	}
})

func (ml *MoonLongitude) MoonGeocentricLongitude(jd, deltaT float64, opt string) float64 {
	tb := moonLongitudeTables()
	jde := jd + deltaT/86400.0

	// ✅ Cek cache: jde DAN opt harus sama
	if ml.cacheResult != nil && ml.cacheJde == jde && ml.cacheOpt == opt {
		return *ml.cacheResult
	}

	t := ml.JulianDay.Jc(jde)
	t1 := math.Pow(t, 1.0)
	t2 := math.Pow(t, 2.0)
	t3 := math.Pow(t, 3.0)
	t4 := math.Pow(t, 4.0)

	l001sum := 0.0
	for aa := 0; aa < 1000; aa++ {
		// CATATAN Go: cegah FMA (arm64) pada fase l1 + l2·t1 (l2 suku utama ~8400 rad/abad). Selisih 1 ULP menggeser
		// Dm Kastner ±1,7e-9 sehingga digit ke-8 kolom CSV berubah (ks.hitung Makkah Syawal 1447, extras).
		// Ditemukan dengan bisection -gcflags=-d=fmahash (sufiks yang MENYALAKAN FMA hanya di titik itu masih gagal).
		l001sum +=
			tb.l001[aa][0] *
				math.Sin(
					tb.l001[aa][1]+
						float64(tb.l001[aa][2]*t1)+
						tb.l001[aa][3]*t2+
						tb.l001[aa][4]*t3+
						tb.l001[aa][5]*t4,
				)
	}

	l002sum := 0.0
	for bb := 0; bb < 1000; bb++ {
		l002sum +=
			tb.l002[bb][0] *
				math.Sin(
					tb.l002[bb][1]+
						tb.l002[bb][2]*t1+
						tb.l002[bb][3]*t2+
						tb.l002[bb][4]*t3+
						tb.l002[bb][5]*t4,
				)
	}

	l003sum := 0.0
	for cc := 0; cc < 1000; cc++ {
		l003sum +=
			tb.l003[cc][0] *
				math.Sin(
					tb.l003[cc][1]+
						tb.l003[cc][2]*t1+
						tb.l003[cc][3]*t2+
						tb.l003[cc][4]*t3+
						tb.l003[cc][5]*t4,
				)
	}

	l004sum := 0.0
	for dd := 0; dd < 1000; dd++ {
		l004sum +=
			tb.l004[dd][0] *
				math.Sin(
					tb.l004[dd][1]+
						tb.l004[dd][2]*t1+
						tb.l004[dd][3]*t2+
						tb.l004[dd][4]*t3+
						tb.l004[dd][5]*t4,
				)
	}

	l005sum := 0.0
	for ee := 0; ee < 1000; ee++ {
		l005sum +=
			tb.l005[ee][0] *
				math.Sin(
					tb.l005[ee][1]+
						tb.l005[ee][2]*t1+
						tb.l005[ee][3]*t2+
						tb.l005[ee][4]*t3+
						tb.l005[ee][5]*t4,
				)
	}

	l006sum := 0.0
	for ff := 0; ff < 1000; ff++ {
		l006sum +=
			tb.l006[ff][0] *
				math.Sin(
					tb.l006[ff][1]+
						tb.l006[ff][2]*t1+
						tb.l006[ff][3]*t2+
						tb.l006[ff][4]*t3+
						tb.l006[ff][5]*t4,
				)
	}

	l007sum := 0.0
	for gg := 0; gg < 1000; gg++ {
		l007sum +=
			tb.l007[gg][0] *
				math.Sin(
					tb.l007[gg][1]+
						tb.l007[gg][2]*t1+
						tb.l007[gg][3]*t2+
						tb.l007[gg][4]*t3+
						tb.l007[gg][5]*t4,
				)
	}

	l008sum := 0.0
	for hh := 0; hh < 1000; hh++ {
		l008sum +=
			tb.l008[hh][0] *
				math.Sin(
					tb.l008[hh][1]+
						tb.l008[hh][2]*t1+
						tb.l008[hh][3]*t2+
						tb.l008[hh][4]*t3+
						tb.l008[hh][5]*t4,
				)
	}

	l009sum := 0.0
	for ii := 0; ii < 1000; ii++ {
		l009sum +=
			tb.l009[ii][0] *
				math.Sin(
					tb.l009[ii][1]+
						tb.l009[ii][2]*t1+
						tb.l009[ii][3]*t2+
						tb.l009[ii][4]*t3+
						tb.l009[ii][5]*t4,
				)
	}

	l010sum := 0.0
	for jj := 0; jj < 1000; jj++ {
		l010sum +=
			tb.l010[jj][0] *
				math.Sin(
					tb.l010[jj][1]+
						tb.l010[jj][2]*t1+
						tb.l010[jj][3]*t2+
						tb.l010[jj][4]*t3+
						tb.l010[jj][5]*t4,
				)
	}

	l011sum := 0.0
	for kk := 0; kk < 1000; kk++ {
		l011sum +=
			tb.l011[kk][0] *
				math.Sin(
					tb.l011[kk][1]+
						tb.l011[kk][2]*t1+
						tb.l011[kk][3]*t2+
						tb.l011[kk][4]*t3+
						tb.l011[kk][5]*t4,
				)
	}

	l012sum := 0.0
	for ll := 0; ll < 1000; ll++ {
		l012sum +=
			tb.l012[ll][0] *
				math.Sin(
					tb.l012[ll][1]+
						tb.l012[ll][2]*t1+
						tb.l012[ll][3]*t2+
						tb.l012[ll][4]*t3+
						tb.l012[ll][5]*t4,
				)
	}

	l013sum := 0.0
	for mm := 0; mm < 337; mm++ {
		l013sum +=
			tb.l013[mm][0] *
				math.Sin(
					tb.l013[mm][1]+
						tb.l013[mm][2]*t1+
						tb.l013[mm][3]*t2+
						tb.l013[mm][4]*t3+
						tb.l013[mm][5]*t4,
				)
	}

	l101sum := 0.0
	for nn := 0; nn < 1199; nn++ {
		l101sum +=
			tb.l101[nn][0] *
				math.Sin(
					tb.l101[nn][1]+
						tb.l101[nn][2]*t1+
						tb.l101[nn][3]*t2+
						tb.l101[nn][4]*t3+
						tb.l101[nn][5]*t4,
				)
	}

	l201sum := 0.0
	for qq := 0; qq < 219; qq++ {
		l201sum +=
			tb.l201[qq][0] *
				math.Sin(
					tb.l201[qq][1]+
						tb.l201[qq][2]*t1+
						tb.l201[qq][3]*t2+
						tb.l201[qq][4]*t3+
						tb.l201[qq][5]*t4,
				)
	}

	l301sum := 0.0
	for rr := 0; rr < 2; rr++ {
		l301sum +=
			tb.l301[rr][0] *
				math.Sin(
					tb.l301[rr][1]+
						tb.l301[rr][2]*t1+
						tb.l301[rr][3]*t2+
						tb.l301[rr][4]*t3+
						tb.l301[rr][5]*t4,
				)
	}

	l0 :=
		l001sum +
			l002sum +
			l003sum +
			l004sum +
			l005sum +
			l006sum +
			l007sum +
			l008sum +
			l009sum +
			l010sum +
			l011sum +
			l012sum +
			l013sum
	l1 := l101sum
	l2 := l201sum
	l3 := l301sum
	l := l0 + l1*t1 + l2*t2 + l3*t3

	// MoonMeanLongitude
	w0 := 3.81034409083088
	w1 := 8399.68473007193
	w2 := -0.0000331895204255009
	w3 := 3.11024944910606e-08
	w4 := -2.03282376489228e-10
	// CATATAN Go: cegah FMA (arm64). w1*t1 besar (~8400·t rad), selisih 1 ULP terbawa ke elemen Besselian dan membesar
	// di kontak gerhana dekat tepi Bumi (lonP4 solarEclipseGlobal 8/1449). Ditemukan dengan -gcflags=-d=fmahash.
	w := w0 + float64(w1*t1) + float64(w2*t2) + float64(w3*t3) + float64(w4*t4)

	// Presesi
	p1 := 5029.0966 - 0.29965
	p2 := 1.112
	p3 := 0.000077
	p4 := -0.00002353
	p := p1*t1 + p2*t2 + p3*t3 + p4*t4

	// TrueGeocentricEclipticLongitude
	moonTrueLon := ml.Mf.Mod(ml.Mf.Deg(w)+l/3600.0+p/3600.0, 360.0)
	nutation := ml.Nt.NutationInLongitude(jd, deltaT)

	// Aberasi
	abr := -0.00019524 - 0.00001059*math.Sin(ml.Mf.Rad(225+477198.9*t))

	// ApparentGeocentricEclipticLongitude
	moonAppaLon := moonTrueLon + nutation + abr

	var result float64
	switch opt {
	case "L0":
		result = l0
	case "L1":
		result = l1
	case "L2":
		result = l2
	case "L3":
		result = l3
	case "L":
		result = l
	case "True":
		result = moonTrueLon
	case "Appa":
		result = moonAppaLon
	default:
		result = moonAppaLon
	}

	// ✅ Simpan ke cache sebelum return
	ml.cacheJde = jde
	ml.cacheOpt = opt
	ml.cacheResult = &result
	return result
}
