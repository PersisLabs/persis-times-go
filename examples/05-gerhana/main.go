// Gerhana Matahari (global & lokal) dan daftar gerhana Bulan/Matahari per rentang tahun Hijriah.
package main

import (
	"fmt"
	"strconv"

	pt "github.com/PersisLabs/persis-times-go"
)

func main() {
	var mf pt.MathFunction
	var jd pt.JulianDay
	nol := 0
	jam := func(x *float64, tz float64) string {
		if x == nil {
			return "-"
		}
		j, _ := strconv.ParseFloat(jd.Jdkm(*x, tz, "JAMDES"), 64)
		return mf.Dhhms(j, "HH:MM:SS", 0, "")
	}

	// 1) Gerhana Matahari global. blnH/thnH = bulan Hijriah tempat gerhana terjadi (akhir bulan).
	var solar pt.SolarEclipseService
	g := solar.SolarEclipseGlobal(9, 1445)
	fmt.Println("Gerhana Matahari Ramadhan 1445 H (global):")
	fmt.Println("  jenis       " + g.Jenis)
	fmt.Println("  puncak      " + jd.Jdkm(*g.MxUT, 0, "") + " " + jam(g.MxUT, 0) + " UT")
	fmt.Println("  di          " + mf.Dddms(*g.LatMx, "", &nol, "LAT") + ", " + mf.Dddms(*g.LonMx, "", &nol, "LON"))
	fmt.Println("  magnitudo   " + mf.RoundDouble(*g.Magnitude, 4))
	fmt.Println("  totalitas   " + mf.Dhhms(*g.DurasiTotalitas, "MMSS", 0, "") + " (di titik puncak)")
	fmt.Println("  lebar jalur " + mf.RoundDouble(*g.Lebar, 0) + " km")

	// 2) Gerhana Matahari lokal: 20 April 2023 dilihat dari Jakarta.
	//    Argumen: blnH, thnH, gLon, gLat, elev, pres, temp, tmZn.
	lokal := solar.SolarEclipseLocal(9, 1444, 106.8456, -6.2088, 8, 1010, 27, 7)
	fmt.Println("\nGerhana Matahari 20 April 2023 dari Jakarta:")
	fmt.Println("  jenis       " + lokal.Jenis)
	fmt.Println("  mulai       " + jam(lokal.U1UT, 7) + " WIB")
	fmt.Println("  puncak      " + jam(lokal.MxUT, 7) + " WIB (tinggi Matahari " + mf.RoundDouble(*lokal.AltMx, 1) + "°)")
	fmt.Println("  selesai     " + jam(lokal.U4UT, 7) + " WIB")
	fmt.Println("  magnitudo   " + mf.RoundDouble(*lokal.Magnitude, 3) + ", tertutup " +
		mf.RoundDouble(*lokal.Obscuration, 1) + "%")

	// 3) Daftar gerhana Bulan 1447–1448 H (waktu dalam UT; tampilkan dalam WIB).
	fmt.Println("\nGerhana Bulan 1447–1448 H (WIB):")
	var lunar pt.LunarEclipseService
	for _, e := range lunar.LunarEclipseGlobalRangeHijri(1447, 1448) {
		total := ""
		if e.DurasiTotal != nil && *e.DurasiTotal != 0 {
			total = ", total " + mf.Dhhm(*e.DurasiTotal, "HHMM", 0, "")
		}
		fmt.Printf("  %-26s puncak %s  %s%s\n", jd.Jdkm(*e.Mx, 7, ""), jam(e.Mx, 7), e.Jenis, total)
	}

	// 4) Daftar gerhana Matahari global 1447–1450 H.
	fmt.Println("\nGerhana Matahari 1447–1450 H:")
	for _, e := range solar.SolarEclipseGlobalRangeHijri(1447, 1450, pt.TimeScaleJdUT) {
		fmt.Printf("  %-26s %s\n", jd.Jdkm(*e.MxUT, 0, ""), e.Jenis)
	}
}
