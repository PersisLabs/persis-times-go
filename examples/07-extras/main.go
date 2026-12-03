// Rumus tingkat aplikasi: kriteria visibilitas, peta zona, Kastner, Vincenty, hari raya, dan fase Bulan.
package main

import (
	"fmt"
	"log"
	"slices"

	pt "github.com/PersisLabs/persis-times-go"
)

func main() {
	var mf pt.MathFunction
	f := mf.RoundDouble // = toStringAsFixed Dart
	ya := func(x float64) string {
		if x >= 0 {
			return "ya"
		}
		return "tidak"
	}
	ve := pt.VisibilityEngine

	// 1) Kriteria visibilitas hilal di satu titik (ghurub 7 Feb 2027, Jakarta).
	// "Akurasi Sedang" = Meeus; "Akurasi Tinggi" = VSOP87D/ELPMPP02.
	astro := ve.AstroUntukAkurasi("Akurasi Sedang")
	ijt := ve.PreHitungIjtimak(9, 1448) // ijtimak menjelang Ramadhan 1448 H
	v := ve.SunsetValues(7, 2, 2027, -6.2088, 106.8456, ijt.JdIjtimak, astro.Sn, astro.Mo)
	fmt.Println("Visibilitas hilal, ghurub 7 Feb 2027, Jakarta:")
	fmt.Println("  tinggi topo " + f(v.MoonAltTopo, 2) + "°, mar'i " + f(v.MoonAltMari, 2) + "°, ARCV " +
		f(v.Arcv, 2) + "°, DAZ " + f(v.Daz, 2) + "°, W " + f(v.W, 3) + "'")
	fmt.Println("  Odeh   q = " + f(ve.QOdeh(v.Arcv, v.W), 3) + "   (≥ 5.65 mata telanjang, ≥ 2.00 alat bantu optik)")
	fmt.Println("  Yallop q = " + f(ve.QYallop(v.ArcvGeo, v.WYallop), 3) + "   (> 0.216 mudah terlihat)")
	maunder := ve.Maunder(v.Arcv, v.Daz)
	fmt.Println("  Maunder  = " + f(maunder, 3) + "   terpenuhi: " + ya(maunder))
	bruin := ve.Bruin(v.Arcv, v.W)
	fmt.Println("  Bruin    = " + f(bruin, 3) + "   terpenuhi: " + ya(bruin))
	s := ve.Saao(v.MoonAltTopo, v.Daz)
	fmt.Println("  SAAO     = optik " + f(s.V1, 3) + ", mata " + f(s.V2, 3))
	mabims := ve.KriteriaMabims(v.MoonAltMari, v.EloGeo)
	fmt.Println("  MABIMS   = " + f(mabims, 3) + "   terpenuhi: " + ya(mabims))
	turki := ve.KriteriaTurki(v.MoonAltGeo, v.EloGeo)
	fmt.Println("  Turki    = " + f(turki, 3) + "   terpenuhi: " + ya(turki))

	// 2) Peta zona visibilitas global (poligon [lat, lon] siap digambar di Leaflet/Mapbox/Google Maps).
	// LatStep, Method, SubuhAngle, Akurasi bertipe pointer: nil = default.
	peta := ve.ComputeVisibility(pt.VisibilityComputeParams{BlnH: 9, ThnH: 1448, TbhHari: 1,
		LatStep: pt.Ptr(5.0), Method: pt.Ptr("Odeh")})
	fmt.Printf("\nPeta Odeh 1 Ramadhan 1448 H (ghurub %d-%d-%d):\n", peta.Info.TglM, peta.Info.BlnM, peta.Info.ThnM)
	zona := []string{"A: mata telanjang", "B: alat optik, bisa mata", "C: alat optik saja", "merah: tidak mungkin"}
	for i, z := range zona {
		fmt.Printf("  zona %-26s poligon %d titik\n", z, len(peta.Polygons[i]))
	}
	garis := 0
	for _, l := range peta.AltitudeLines {
		if len(l) > 0 {
			garis++
		}
	}
	fmt.Printf("  garis ketinggian 0°–5°: %d garis\n", garis)

	// 3) Model Kastner: kecerahan hilal relatif terhadap langit senja (Dm ≥ 1 = berpeluang terlihat).
	obs := pt.KastnerObserver{Name: "INDONESIA Jakarta", Lat: -6.2088, Lon: 106.8456, Elev: 8, Tz: 7, Temp: 10, Pres: 1010}
	k, err := pt.Kastner.HitungKastner(pt.KastnerInput{BlnH: 9, ThnH: 1448, TambahHari: 1, JumlahMenit: 40,
		Mode: pt.KastnerModeKasatMata, Obs: obs, Sky: pt.NewKastnerOptics(), Hilal: pt.NewKastnerOptics()})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("\nKastner %s %d H, %s, %s, ghurub %s:\n", k.NamaBulan, k.ThnH, k.Lokasi, k.Masehi, k.SunsetStr)
	for i, langit := range []string{"bersih (k=0.2)", "moderat (k=0.4)", "kotor (k=0.6)"} {
		fmt.Printf("  langit %-16s Dm maks %s, pertama terlihat %s\n", langit, f(slices.Max(k.Dm[i]), 2), k.FirstStr[i])
	}

	// 4) Jarak geodesik Vincenty (WGS84).
	d := pt.Vincenty.VincentyDistance(-6.2088, 106.8456, -6.9175, 107.6191) // Jakarta → Bandung
	fmt.Println("\nJakarta → Bandung: " + f(d.JarakKm, 2) + " km, azimut " + f(d.AzimutAwal, 2) + "°")

	// 5) Hari raya berikutnya & malam Ramadhan (kalender "mabims" | "turki" | "ummulqura").
	for _, key := range []string{"mabims", "turki"} {
		h := pt.HariRaya.HariRayaBerikutnya(key, pt.TanggalSipil{Tahun: 2026, Bulan: 12, Tanggal: 2})
		fmt.Printf("Hari raya (%-6s): 1 Ramadhan %s, Idulfitri %s, Iduladha %s\n", key,
			h.Ramadan.Iso[:10], h.Fitri.Iso[:10], h.Adha.Iso[:10])
	}
	var rh pt.RamadanHelper
	fmt.Printf("Malam 7 Feb 2027 sudah Ramadhan? %t; malam 6 Feb? %t\n",
		rh.IsRamadanMalam(7, 2, 2027, "mabims"), rh.IsRamadanMalam(6, 2, 2027, "mabims"))

	// 6) Fase Bulan setahun (waktu lokal).
	fmt.Println("\nFase Bulan Januari–Februari 2027 (WIB):")
	nama := pt.NamaFaseBulan()
	for _, e := range pt.FaseBulan.FaseBulanSetahun(2027, 7) {
		if e.Bulan <= 2 {
			fmt.Printf("  %02d-%02d-%d %s  %s\n", e.Tanggal, e.Bulan, e.Tahun, mf.Dhhm(e.Hour, "HH:MM", 0, ""), nama[e.Kind])
		}
	}
}
