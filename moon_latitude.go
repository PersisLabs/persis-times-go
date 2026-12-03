package persistimes

import (
	"math"
	"sync"
)

// MoonLatitude: port MoonLatitude (Dart). Lintang geosentrik Bulan ELP/MPP02. Nilai nol siap dipakai.
//
// Seperti Java/Dart, struct ini menyimpan cache 1-slot (jde, opt) sehingga method-nya memakai receiver pointer dan
// satu nilai tidak aman dipakai bersamaan dari beberapa goroutine; buat satu nilai per goroutine.
type MoonLatitude struct {
	JulianDay JulianDay
	Mf        MathFunction
	Jd        JulianDay

	// ═══════════════════════════════════════════════════════════════
	// ── CACHE ─────────────────────────────────────────────────────
	// Key cache: (jde, opt) — sama seperti MoonLongitude, karena
	// "Appa" vs "True" mengubah hasil akhir (ada/tidaknya term abr).
	// ═══════════════════════════════════════════════════════════════
	cacheJde    float64
	cacheOpt    string
	cacheResult *float64
}

// moonLatitudeData: tabel MoonLatitude (Java: field static dimuat saat class-init). Di Go dimuat malas pada pemakaian
// pertama lewat moonLatitudeTables supaya import paket tidak langsung memuat data; aman lintas goroutine.
type moonLatitudeData struct {
	b001, b002, b003, b004, b005, b006, b007, b008, b101, b201 [][]float64
}

var moonLatitudeTables = sync.OnceValue(func() *moonLatitudeData {
	return &moonLatitudeData{
		b001: dataTable("MoonDataB001", "elpMpp02MtB0"),
		b002: dataTable("MoonDataB002", "elpMpp02MtB0"),
		b003: dataTable("MoonDataB003", "elpMpp02MtB0"),
		b004: dataTable("MoonDataB004", "elpMpp02MtB0"),
		b005: dataTable("MoonDataB005", "elpMpp02MtB0"),
		b006: dataTable("MoonDataB006", "elpMpp02MtB0"),
		b007: dataTable("MoonDataB007", "elpMpp02MtB0"),
		b008: dataTable("MoonDataB008", "elpMpp02MtB0"),
		b101: dataTable("MoonDataB101", "elpMpp02MtB1"),
		b201: dataTable("MoonDataB201", "elpMpp02MtB2"),
	}
})

func (mb *MoonLatitude) MoonGeocentricLatitude(jd, deltaT float64, opt string) float64 {
	tb := moonLatitudeTables()
	jde := jd + deltaT/86400.0

	// ✅ Cek cache: jde DAN opt harus sama
	if mb.cacheResult != nil && mb.cacheJde == jde && mb.cacheOpt == opt {
		return *mb.cacheResult
	}

	// waktu Julian Century
	t := mb.JulianDay.Jc(jde)
	t1 := math.Pow(t, 1.0)
	t2 := math.Pow(t, 2.0)
	t3 := math.Pow(t, 3.0)
	t4 := math.Pow(t, 4.0)

	b001sum := 0.0
	for aa := 0; aa < 1000; aa++ {
		b001sum +=
			tb.b001[aa][0] *
				math.Sin(
					tb.b001[aa][1]+
						tb.b001[aa][2]*t1+
						tb.b001[aa][3]*t2+
						tb.b001[aa][4]*t3+
						tb.b001[aa][5]*t4,
				)
	}

	b002sum := 0.0
	for bb := 0; bb < 1000; bb++ {
		b002sum +=
			tb.b002[bb][0] *
				math.Sin(
					tb.b002[bb][1]+
						tb.b002[bb][2]*t1+
						tb.b002[bb][3]*t2+
						tb.b002[bb][4]*t3+
						tb.b002[bb][5]*t4,
				)
	}

	b003sum := 0.0
	for cc := 0; cc < 1000; cc++ {
		b003sum +=
			tb.b003[cc][0] *
				math.Sin(
					tb.b003[cc][1]+
						tb.b003[cc][2]*t1+
						tb.b003[cc][3]*t2+
						tb.b003[cc][4]*t3+
						tb.b003[cc][5]*t4,
				)
	}

	b004sum := 0.0
	for dd := 0; dd < 1000; dd++ {
		b004sum +=
			tb.b004[dd][0] *
				math.Sin(
					tb.b004[dd][1]+
						tb.b004[dd][2]*t1+
						tb.b004[dd][3]*t2+
						tb.b004[dd][4]*t3+
						tb.b004[dd][5]*t4,
				)
	}

	b005sum := 0.0
	for ee := 0; ee < 1000; ee++ {
		b005sum +=
			tb.b005[ee][0] *
				math.Sin(
					tb.b005[ee][1]+
						tb.b005[ee][2]*t1+
						tb.b005[ee][3]*t2+
						tb.b005[ee][4]*t3+
						tb.b005[ee][5]*t4,
				)
	}

	b006sum := 0.0
	for ff := 0; ff < 1000; ff++ {
		b006sum +=
			tb.b006[ff][0] *
				math.Sin(
					tb.b006[ff][1]+
						tb.b006[ff][2]*t1+
						tb.b006[ff][3]*t2+
						tb.b006[ff][4]*t3+
						tb.b006[ff][5]*t4,
				)
	}

	b007sum := 0.0
	for gg := 0; gg < 1000; gg++ {
		b007sum +=
			tb.b007[gg][0] *
				math.Sin(
					tb.b007[gg][1]+
						tb.b007[gg][2]*t1+
						tb.b007[gg][3]*t2+
						tb.b007[gg][4]*t3+
						tb.b007[gg][5]*t4,
				)
	}

	b008sum := 0.0
	for hh := 0; hh < 380; hh++ {
		b008sum +=
			tb.b008[hh][0] *
				math.Sin(
					tb.b008[hh][1]+
						tb.b008[hh][2]*t1+
						tb.b008[hh][3]*t2+
						tb.b008[hh][4]*t3+
						tb.b008[hh][5]*t4,
				)
	}

	b101sum := 0.0
	for ii := 0; ii < 516; ii++ {
		b101sum +=
			tb.b101[ii][0] *
				math.Sin(
					tb.b101[ii][1]+
						tb.b101[ii][2]*t1+
						tb.b101[ii][3]*t2+
						tb.b101[ii][4]*t3+
						tb.b101[ii][5]*t4,
				)
	}

	b201sum := 0.0
	for jj := 0; jj < 52; jj++ {
		b201sum +=
			tb.b201[jj][0] *
				math.Sin(
					tb.b201[jj][1]+
						tb.b201[jj][2]*t1+
						tb.b201[jj][3]*t2+
						tb.b201[jj][4]*t3+
						tb.b201[jj][5]*t4,
				)
	}

	b0 :=
		b001sum +
			b002sum +
			b003sum +
			b004sum +
			b005sum +
			b006sum +
			b007sum +
			b008sum
	b1 := b101sum
	b2 := b201sum

	b := b0 + b1*t1 + b2*t2

	abr := -0.00001754 * math.Sin(mb.Mf.Rad(183.3+483202.0*t))

	moonLat := b/3600.0 + abr

	var result float64
	switch opt {
	case "Appa":
		result = moonLat
	case "True":
		result = b / 3600.0
	default:
		result = moonLat
	}

	// ✅ Simpan ke cache sebelum return
	mb.cacheJde = jde
	mb.cacheOpt = opt
	mb.cacheResult = &result
	return result
}
