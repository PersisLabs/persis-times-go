// Posisi Matahari & Bulan: ringkasan efemeris, fungsi tingkat rendah, Meeus, dan format sudut/jam.
package main

import (
	"fmt"
	"strconv"

	pt "github.com/PersisLabs/persis-times-go"
)

func main() {
	var mf pt.MathFunction
	var jdc pt.JulianDay
	satu := 1
	gLon, gLat, elev := 106.8456, -6.2088, 8.0

	// 1) Ringkasan efemeris siap pakai (geosentris & toposentris).
	//    Argumen: tglM, blnM, thnM, jam, menit, detik (06:00 WIB), gLon, gLat, elev, tmZn, temp, pres, deltaT (nil = otomatis).
	var ss pt.SunService
	var ms pt.MoonService
	sun := ss.Calculate(2, 12, 2026, 6, 0, 0, gLon, gLat, elev, 7, 27, 1010, nil)
	moon := ms.Calculate(2, 12, 2026, 6, 0, 0, gLon, gLat, elev, 7, 27, 1010, nil)
	fmt.Println("2 Des 2026 06:00 WIB, Jakarta (JD " + strconv.FormatFloat(sun.Jd, 'f', -1, 64) + ", ΔT " +
		mf.RoundDouble(sun.DeltaT, 2) + " s)")
	fmt.Println("  Matahari: deklinasi " + mf.Dddms(sun.GeoDeclinationApparent, "", &satu, "") + ", jarak " +
		mf.RoundDouble(sun.GeoDistanceAu, 6) + " AU")
	fmt.Println("  Bulan   : RA " + mf.Dhhms(moon.GeoRightAscensionApparent/15, "HH:MM:SS", 1, "") +
		", deklinasi " + mf.Dddms(moon.GeoDeclinationApparent, "", &satu, ""))
	fmt.Println("            jarak " + mf.RoundDouble(moon.GeoDistanceKm, 0) + " km, iluminasi " +
		mf.RoundDouble(moon.GeoIlluminatedFraction, 1) + "%")
	fmt.Println("            tinggi " + mf.RoundDouble(moon.TopoAltitudeCenterObserved, 2) + "°, azimut " +
		mf.RoundDouble(moon.TopoAzimuthApparent, 2) + "°")
	jamLokal := func(x *float64) string {
		if x == nil || *x == 0 {
			return "-"
		}
		j, _ := strconv.ParseFloat(jdc.Jdkm(*x, 7, "JAMDES"), 64)
		return mf.Dhhm(j, "HH:MM", 0, "")
	}
	fmt.Println("            terbit " + jamLokal(moon.JdMoonRise) + ", transit " + jamLokal(moon.JdMoonTransit) +
		", terbenam " + jamLokal(moon.JdMoonSet) + " WIB")

	// 2) Fungsi tingkat rendah: argumen (jd UT, deltaT, bujur, lintang, elevasi, ...).
	jd := jdc.Kmjd(2, 12, 2026, 6.0, 7)
	var dyn pt.DynamicalTime
	dT := dyn.DeltaT(jd)
	var sf pt.SunFunction
	var mo pt.MoonFunction
	fmt.Println("\nFungsi tingkat rendah:")
	fmt.Println("  bujur ekliptika Matahari (apparent) " + mf.RoundDouble(sf.SunGeocentricLongitude(jd, dT, "Appa"), 6) + "°")
	fmt.Println("  equation of time                   " + mf.Dhhms(sf.EquationOfTime(jd, dT), "MMSS", 1, "+-"))
	fmt.Println("  tinggi Bulan toposentris (htc)     " +
		mf.RoundDouble(mo.MoonTopocentricAltitude(jd, dT, gLon, gLat, elev, 1010, 27, "htc"), 4) + "°")
	fmt.Println("  elongasi Bulan–Matahari (geo)      " + mf.RoundDouble(mo.MoonSunGeocentricElongation(jd, dT), 4) + "°")

	// 3) Algoritma Meeus (lebih ringan, presisi sedikit di bawah VSOP87/ELP).
	var sc pt.SunCalculator
	fmt.Println("  deklinasi Matahari Meeus vs VSOP   " + mf.RoundDouble(sc.SunGeocentricDeclination(jd, dT), 6) +
		"° vs " + mf.RoundDouble(sf.SunGeocentricDeclination(jd, dT), 6) + "°")

	// 4) Format sudut & jam (Go tidak punya overload: semua parameter ditulis, nilai default Dart tertera di godoc).
	dua := 2
	fmt.Println("\nFormat:")
	fmt.Println("  dddms(-6.2088, LINTANG)  " + mf.Dddms(-6.2088, "", &dua, "L"))
	fmt.Println("  dddms(106.8456, BUJUR)   " + mf.Dddms(106.8456, "", &dua, "B"))
	fmt.Println("  dhhms(17.9333)           " + mf.Dhhms(17.9333, "HH:MM:SS", 2, ""))
	fmt.Println("  dhhm(17.9333)            " + mf.Dhhm(17.9333, "HH:MM", 0, ""))
}
