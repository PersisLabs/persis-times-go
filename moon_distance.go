package persistimes

import (
	"math"
	"sync"
)

// MoonDistance: port MoonDistance (Dart). Jarak geosentrik Bulan ELP/MPP02. Nilai nol siap dipakai.
//
// Seperti Java/Dart, struct ini menyimpan cache 1-slot (jde, opt) sehingga method-nya memakai receiver pointer dan
// satu nilai tidak aman dipakai bersamaan dari beberapa goroutine; buat satu nilai per goroutine.
type MoonDistance struct {
	Mf        MathFunction
	JulianDay JulianDay

	// ═══════════════════════════════════════════════════════════════
	// ── CACHE ─────────────────────────────────────────────────────
	// Key cache: (jde, opt) — opt menentukan satuan output (KM/AU/ER/
	// R0/R1/dst), tapi seluruh series (r0,r1,r2,r3,abr) dihitung dari
	// jde yang sama. Karena opt mengubah HASIL AKHIR (konversi satuan
	// berbeda untuk KM vs AU vs R0 dst), key tetap menyertakan opt
	// agar aman.
	// ═══════════════════════════════════════════════════════════════
	cacheJde    float64
	cacheOpt    string
	cacheResult *float64
}

// moonDistanceData: tabel MoonDistance (Java: field static dimuat saat class-init). Di Go dimuat malas pada pemakaian
// pertama lewat moonDistanceTables supaya import paket tidak langsung memuat data; aman lintas goroutine.
type moonDistanceData struct {
	r001, r002, r003, r004, r005, r006, r007, r008, r009, r010, r011, r012, r013, r101, r201, r301 [][]float64
}

var moonDistanceTables = sync.OnceValue(func() *moonDistanceData {
	return &moonDistanceData{
		r001: dataTable("MoonDataR001", "elpMpp02MtR0"),
		r002: dataTable("MoonDataR002", "elpMpp02MtR0"),
		r003: dataTable("MoonDataR003", "elpMpp02MtR0"),
		r004: dataTable("MoonDataR004", "elpMpp02MtR0"),
		r005: dataTable("MoonDataR005", "elpMpp02MtR0"),
		r006: dataTable("MoonDataR006", "elpMpp02MtR0"),
		r007: dataTable("MoonDataR007", "elpMpp02MtR0"),
		r008: dataTable("MoonDataR008", "elpMpp02MtR0"),
		r009: dataTable("MoonDataR009", "elpMpp02MtR0"),
		r010: dataTable("MoonDataR010", "elpMpp02MtR0"),
		r011: dataTable("MoonDataR011", "elpMpp02MtR0"),
		r012: dataTable("MoonDataR012", "elpMpp02MtR0"),
		r013: dataTable("MoonDataR013", "elpMpp02MtR0"),
		r101: dataTable("MoonDataR101", "elpMpp02MtR1"),
		r201: dataTable("MoonDataR201", "elpMpp02MtR2"),
		r301: dataTable("MoonDataR301", "elpMpp02MtR3"),
	}
})

func (md *MoonDistance) MoonGeocentricDistance(jd, deltaT float64, opt string) float64 {
	tb := moonDistanceTables()
	jde := jd + deltaT/86400.0

	// ✅ Cek cache: jde DAN opt harus sama
	if md.cacheResult != nil && md.cacheJde == jde && md.cacheOpt == opt {
		return *md.cacheResult
	}

	t := md.JulianDay.Jc(jde)
	t1 := math.Pow(t, 1.0)
	t2 := math.Pow(t, 2.0)
	t3 := math.Pow(t, 3.0)
	t4 := math.Pow(t, 4.0)

	r001sum := 0.0
	for i := 0; i < 1000; i++ {
		r001sum +=
			tb.r001[i][0] *
				math.Sin(
					tb.r001[i][1]+
						tb.r001[i][2]*t1+
						tb.r001[i][3]*t2+
						tb.r001[i][4]*t3+
						tb.r001[i][5]*t4,
				)
	}

	r002sum := 0.0
	for i := 0; i < 1000; i++ {
		r002sum +=
			tb.r002[i][0] *
				math.Sin(
					tb.r002[i][1]+
						tb.r002[i][2]*t1+
						tb.r002[i][3]*t2+
						tb.r002[i][4]*t3+
						tb.r002[i][5]*t4,
				)
	}

	r003sum := 0.0
	for i := 0; i < 1000; i++ {
		r003sum +=
			tb.r003[i][0] *
				math.Sin(
					tb.r003[i][1]+
						tb.r003[i][2]*t1+
						tb.r003[i][3]*t2+
						tb.r003[i][4]*t3+
						tb.r003[i][5]*t4,
				)
	}

	r004sum := 0.0
	for i := 0; i < 1000; i++ {
		r004sum +=
			tb.r004[i][0] *
				math.Sin(
					tb.r004[i][1]+
						tb.r004[i][2]*t1+
						tb.r004[i][3]*t2+
						tb.r004[i][4]*t3+
						tb.r004[i][5]*t4,
				)
	}

	r005sum := 0.0
	for i := 0; i < 1000; i++ {
		r005sum +=
			tb.r005[i][0] *
				math.Sin(
					tb.r005[i][1]+
						tb.r005[i][2]*t1+
						tb.r005[i][3]*t2+
						tb.r005[i][4]*t3+
						tb.r005[i][5]*t4,
				)
	}

	r006sum := 0.0
	for i := 0; i < 1000; i++ {
		r006sum +=
			tb.r006[i][0] *
				math.Sin(
					tb.r006[i][1]+
						tb.r006[i][2]*t1+
						tb.r006[i][3]*t2+
						tb.r006[i][4]*t3+
						tb.r006[i][5]*t4,
				)
	}

	r007sum := 0.0
	for i := 0; i < 1000; i++ {
		r007sum +=
			tb.r007[i][0] *
				math.Sin(
					tb.r007[i][1]+
						tb.r007[i][2]*t1+
						tb.r007[i][3]*t2+
						tb.r007[i][4]*t3+
						tb.r007[i][5]*t4,
				)
	}

	r008sum := 0.0
	for i := 0; i < 1000; i++ {
		r008sum +=
			tb.r008[i][0] *
				math.Sin(
					tb.r008[i][1]+
						tb.r008[i][2]*t1+
						tb.r008[i][3]*t2+
						tb.r008[i][4]*t3+
						tb.r008[i][5]*t4,
				)
	}

	r009sum := 0.0
	for i := 0; i < 1000; i++ {
		r009sum +=
			tb.r009[i][0] *
				math.Sin(
					tb.r009[i][1]+
						tb.r009[i][2]*t1+
						tb.r009[i][3]*t2+
						tb.r009[i][4]*t3+
						tb.r009[i][5]*t4,
				)
	}

	r010sum := 0.0
	for i := 0; i < 1000; i++ {
		r010sum +=
			tb.r010[i][0] *
				math.Sin(
					tb.r010[i][1]+
						tb.r010[i][2]*t1+
						tb.r010[i][3]*t2+
						tb.r010[i][4]*t3+
						tb.r010[i][5]*t4,
				)
	}

	r011sum := 0.0
	for i := 0; i < 1000; i++ {
		r011sum +=
			tb.r011[i][0] *
				math.Sin(
					tb.r011[i][1]+
						tb.r011[i][2]*t1+
						tb.r011[i][3]*t2+
						tb.r011[i][4]*t3+
						tb.r011[i][5]*t4,
				)
	}

	r012sum := 0.0
	for i := 0; i < 1000; i++ {
		r012sum +=
			tb.r012[i][0] *
				math.Sin(
					tb.r012[i][1]+
						tb.r012[i][2]*t1+
						tb.r012[i][3]*t2+
						tb.r012[i][4]*t3+
						tb.r012[i][5]*t4,
				)
	}

	r013sum := 0.0
	for i := 0; i < 819; i++ {
		r013sum +=
			tb.r013[i][0] *
				math.Sin(
					tb.r013[i][1]+
						tb.r013[i][2]*t1+
						tb.r013[i][3]*t2+
						tb.r013[i][4]*t3+
						tb.r013[i][5]*t4,
				)
	}

	r101sum := 0.0
	for i := 0; i < 1165; i++ {
		r101sum +=
			tb.r101[i][0] *
				math.Sin(
					tb.r101[i][1]+
						tb.r101[i][2]*t1+
						tb.r101[i][3]*t2+
						tb.r101[i][4]*t3+
						tb.r101[i][5]*t4,
				)
	}

	r201sum := 0.0
	for i := 0; i < 210; i++ {
		r201sum +=
			tb.r201[i][0] *
				math.Sin(
					tb.r201[i][1]+
						tb.r201[i][2]*t1+
						tb.r201[i][3]*t2+
						tb.r201[i][4]*t3+
						tb.r201[i][5]*t4,
				)
	}

	r301sum := 0.0
	for i := 0; i < 2; i++ {
		r301sum +=
			tb.r301[i][0] *
				math.Sin(
					tb.r301[i][1]+
						tb.r301[i][2]*t1+
						tb.r301[i][3]*t2+
						tb.r301[i][4]*t3+
						tb.r301[i][5]*t4,
				)
	}

	r0 :=
		r001sum +
			r002sum +
			r003sum +
			r004sum +
			r005sum +
			r006sum +
			r007sum +
			r008sum +
			r009sum +
			r010sum +
			r011sum +
			r012sum +
			r013sum

	r1 := r101sum
	r2 := r201sum
	r3 := r301sum

	rp := r0 + r1*t1 + r2*t2 + r3*t3
	abr := 0.0708 * math.Cos(md.Mf.Rad(225.0+477198.9*t))

	r := r0 + r1*t1 + r2*t2 + r3*t3 + abr

	rKM := r
	rAU := r / 149597870.7
	rER := r / 6371.0

	var result float64
	switch opt {
	case "R0":
		result = r0
	case "R1":
		result = r1
	case "R2":
		result = r2
	case "R3":
		result = r3
	case "Rp":
		result = rp
	case "R":
		result = r
	case "KM":
		result = rKM
	case "AU":
		result = rAU
	case "ER":
		result = rER
	default:
		result = rKM
	}

	// ✅ Simpan ke cache sebelum return
	md.cacheJde = jde
	md.cacheOpt = opt
	md.cacheResult = &result
	return result
}
