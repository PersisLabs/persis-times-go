// Waktu salat harian & bulanan (Jakarta, metode Persatuan Islam).
package main

import (
	"fmt"
	"time"

	pt "github.com/PersisLabs/persis-times-go"
)

func main() {
	var mf pt.MathFunction
	var salat pt.SalatService
	gLon, gLat, elev, tmZn := 106.8456, -6.2088, 8.0, 7.0
	jam := func(v pt.SalatValue) string { return mf.Dhhm(*v.Time, "HH:MM", 0, "") }

	// 1) Jadwal satu hari. Setiap waktu berupa SalatValue{Time: jam desimal | nil, Status}.
	hari := salat.WaktuSalatHarianTanggal(time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC), gLon, gLat, elev, tmZn,
		pt.PrayerMethodPersatuanIslam, pt.Ihtiyath{})
	fmt.Println("Jakarta, 2 Desember 2026 (Persatuan Islam):")
	for _, w := range hari.AsMap() {
		s := string(w.Nilai.Status)
		if w.Nilai.IsNormal() {
			s = jam(w.Nilai)
		}
		fmt.Printf("  %-9s %s\n", w.Nama, s)
	}

	// 2) Bandingkan metode: sudut Subuh/Isya berbeda.
	fmt.Println("\nSubuh & Isya per metode:")
	for _, m := range []pt.PrayerMethod{pt.PrayerMethodKemenagRI, pt.PrayerMethodMuhammadiyah,
		pt.PrayerMethodMuslimWorldLeague, pt.PrayerMethodUmmulQura} {
		r := salat.WaktuSalatHarianIhtiyath(2, 12, 2026, gLon, gLat, elev, tmZn, m, pt.Ihtiyath{}, nil)
		fmt.Printf("  %-20s subuh %s  isya %s\n", m.Name, jam(r.Subuh), jam(r.Isya))
	}

	// 3) Metode kustom + ihtiyath (menit pengaman) per waktu; waktu yang tidak diisi = 0 menit.
	kustom := salat.WaktuSalatHarianTanggal(time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC), gLon, gLat, elev, tmZn,
		pt.PrayerMethodCustom("Kustom -19/-17", -19, -17), pt.Ihtiyath{Subuh: 3, Magrib: 3})
	fmt.Printf("\nKustom -19/-17 (+3 menit): subuh %s, magrib %s\n", jam(kustom.Subuh), jam(kustom.Magrib))

	// 4) Jadwal rentang tanggal (mis. awal Ramadhan 1448 H), satu SalatHarian per hari.
	rentang := salat.JadwalSalat(time.Date(2027, 2, 8, 0, 0, 0, 0, time.UTC), time.Date(2027, 2, 12, 0, 0, 0, 0, time.UTC),
		gLon, gLat, elev, tmZn, pt.PrayerMethodPersatuanIslam, pt.Ihtiyath{})
	fmt.Println("\nTanggal      Subuh  Magrib Isya")
	for _, h := range rentang {
		fmt.Printf("  %02d-%02d-%d %s  %s  %s\n", h.Tanggal, h.Bulan, h.Tahun,
			jam(h.Waktu.Subuh), jam(h.Waktu.Magrib), jam(h.Waktu.Isya))
	}

	// 5) Lintang tinggi: status bukan "normal" ketika Matahari tidak cukup turun.
	oslo := salat.WaktuSalatHarianIhtiyath(21, 6, 2027, 10.75, 59.91, 0, 2, pt.PrayerMethodMuslimWorldLeague,
		pt.Ihtiyath{}, nil)
	fmt.Printf("\nOslo, 21 Juni 2027: subuh = %s, isya = %s\n", oslo.Subuh.Status, oslo.Isya.Status)
}
