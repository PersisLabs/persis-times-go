package persistimes

import (
	"math"
	"slices"
)

// FaseBulan: port extras/fase-bulan.ts (_computeYearEvents dari moon_phase_page.dart, aplikasi PERSIS TIMES,
// lib/pages/lainnya_page/) — daftar fase utama Bulan (Bulan Baru, Kuartir Pertama, Purnama, Kuartir Akhir) dalam
// satu tahun Masehi pada zona waktu tertentu.
type faseBulan struct{}

// FaseBulan: lihat faseBulan.
var FaseBulan faseBulan

const (
	// FaseBulanSynodicMonth: bulan sinodis rata-rata (hari).
	FaseBulanSynodicMonth = 29.530588861
	// FaseBulanJde2000NewMoon: JDE Bulan Baru acuan (k = 0, 6 Jan 2000).
	FaseBulanJde2000NewMoon = 2451550.09766
)

var namaFaseBulan = [5]string{
	"",
	"Bulan Baru (New Moon)",
	"Kuartir Pertama",
	"Bulan Purnama (Full Moon)",
	"Kuartir Akhir",
}

// NamaFaseBulan: nama fase (indeks = jenis: 1 = Bulan Baru, 2 = Kuartir Pertama, 3 = Purnama, 4 = Kuartir Akhir; TS
// JenisFaseBulan). Salinan baru setiap pemanggilan.
func NamaFaseBulan() []string {
	return slices.Clone(namaFaseBulan[:])
}

// FaseBulanSetahun: semua fase utama Bulan pada tahun Masehi year (zona waktu tmZn jam), terurut menurut waktu. Waktu
// fase dari MoonFunction.MoonPhasesModified (JDE) dikurangi ΔT.
func (faseBulan) FaseBulanSetahun(year int, tmZn float64) []MoonPhaseEvent {
	var jdc JulianDay
	var mf MoonFunction
	var dt DynamicalTime
	events := []MoonPhaseEvent{}

	jdYearStart := jdc.Kmjd(1, 1, float64(year), 0, tmZn)
	kApprox := (jdYearStart - FaseBulanJde2000NewMoon) / FaseBulanSynodicMonth
	kStart := math.Floor(kApprox) - 1

	// ~15 lunasi cukup untuk menutupi 1 tahun penuh + buffer
	for i := 0; i <= 14; i++ {
		k := kStart + float64(i)
		for kind := 1; kind <= 4; kind++ {
			jde := mf.MoonPhasesModified(dartToInt(k+17050), 0, kind)
			deltaTApprox := dt.DeltaT(jde)
			jdUT := jde - deltaTApprox/86400.0

			thn := extrasParseIntJs(jdc.Jdkm(jdUT, tmZn, "THN"))
			if math.IsNaN(thn) || thn != float64(year) {
				continue
			}

			bln := extrasParseIntJs(jdc.Jdkm(jdUT, tmZn, "BLN"))
			tgl := extrasParseIntJs(jdc.Jdkm(jdUT, tmZn, "TGL"))
			jam := parseFloat(jdc.Jdkm(jdUT, tmZn, "JAMDES"))

			e := MoonPhaseEvent{Tahun: int(thn), Bulan: 1, Tanggal: 1, Hour: 0, Kind: kind, JdUT: jdUT}
			if !math.IsNaN(bln) {
				e.Bulan = int(bln)
			}
			if !math.IsNaN(tgl) {
				e.Tanggal = int(tgl)
			}
			if !math.IsNaN(jam) {
				e.Hour = jam
			}
			events = append(events, e)
		}
	}

	slices.SortStableFunc(events, func(a, b MoonPhaseEvent) int {
		cmp := a.Tahun - b.Tahun
		if cmp == 0 {
			cmp = a.Bulan - b.Bulan
		}
		if cmp == 0 {
			cmp = a.Tanggal - b.Tanggal
		}
		if cmp != 0 {
			return cmp
		}
		d := a.Hour - b.Hour
		switch {
		case d < 0:
			return -1
		case d > 0:
			return 1
		}
		return 0
	})

	return events
}
