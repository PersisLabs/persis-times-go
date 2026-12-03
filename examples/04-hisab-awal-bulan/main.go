// Hisab awal bulan: ijtimak, ghurub, data hilal, dan status kriteria (awal Ramadhan 1448 H, Jakarta).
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
	tmZn := 7.0
	waktu := func(x float64) string {
		j, _ := strconv.ParseFloat(jd.Jdkm(x, tmZn, "JAMDES"), 64)
		return jd.Jdkm(x, tmZn, "") + " " + mf.Dhhms(j, "HH:MM:SS", 0, "") + " WIB"
	}
	status := func(s float64) string {
		if s == 1 {
			return "memenuhi"
		}
		return "tidak memenuhi"
	}

	for _, tbhHari := range []int{0, 1} {
		var svc pt.HisabAwalBulanService
		h := svc.Hitung(
			9, 1448, // bulan & tahun Hijriah yang dicari awalnya
			106.8456, -6.2088, // gLon, gLat
			tmZn, 8, // tmZn, elev
			1010, 27, // pres (mbar), temp (°C)
			tbhHari, // 0 = ghurub hari ijtimak, 1 = sehari sesudahnya
			1)       // optKriteria

		terbenam := "-"
		if h.MoonsetJD != nil {
			terbenam = waktu(*h.MoonsetJD)
		}
		fmt.Printf("Hilal awal Ramadhan 1448 H, Jakarta (tbhHari = %d)\n", tbhHari)
		fmt.Println("  Ijtimak (geosentris)   " + waktu(h.GeojdIjtimak))
		fmt.Println("  Ghurub Matahari        " + waktu(h.SunsetJD))
		fmt.Println("  Terbenam Bulan         " + terbenam)
		fmt.Println("  Umur hilal             " + mf.Dhhm((h.SunsetJD-h.GeojdIjtimak)*24, "HHMM", 0, ""))
		fmt.Println("  Tinggi hilal hakiki    " + mf.Dddms(h.MoonTopo.AltitudeAirlessCenter, "", &nol, "") +
			" (toposentris, pusat piringan)")
		fmt.Println("  Tinggi hilal mar'i     " + mf.Dddms(h.MoonTopo.AltitudeObservedUpper, "", &nol, "") +
			" (+refraksi, piringan atas)")
		fmt.Println("  Elongasi (geo / topo)  " + mf.RoundDouble(h.Hilal.ElongationGeo, 2) + "° / " +
			mf.RoundDouble(h.Hilal.ElongationTopo, 2) + "°")
		fmt.Println("  q Odeh                 " + mf.RoundDouble(h.Hilal.QOdeh, 3))
		fmt.Println("  Kriteria MABIMS        " + status(h.ImkanMabimsStatus))
		fmt.Println("  Kriteria Turki/KHGT    " + status(h.ImkanTurkiStatus))
		fmt.Println("  Wujudul hilal          " + status(h.WujudHilalStatus) + "\n")
	}
}
