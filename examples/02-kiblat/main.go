// Arah kiblat, jarak ke Ka'bah, bayangan kiblat, dan rashdul kiblat.
package main

import (
	"fmt"
	"strconv"

	pt "github.com/PersisLabs/persis-times-go"
)

func main() {
	var mf pt.MathFunction
	var jd pt.JulianDay
	dua := 2

	var qs pt.QiblaService
	q := qs.GetQibla(2, 12, 2026, 106.8456, -6.2088, 7, "spherical")
	fmt.Println("Kiblat dari Jakarta:")
	fmt.Println("  arah (bola)      " + mf.Dddms(q.ArahSpherical, "", &dua, ""))
	fmt.Println("  arah (ellipsoid) " + mf.Dddms(q.ArahEllipsoid, "", &dua, ""))
	fmt.Println("  arah (Vincenty)  " + mf.Dddms(q.ArahVincenty, "", &dua, "") + "  = " +
		mf.RoundDouble(q.ArahVincenty, 4) + "° dari utara")
	fmt.Println("  jarak (Vincenty) " + mf.RoundDouble(q.JarakVincentyKm, 1) + " km")
	bayangan := "-"
	if q.Bayangan1 != nil {
		bayangan = mf.Dhhms(*q.Bayangan1, "HH:MM:SS", 0, "")
	}
	fmt.Println("  bayangan kiblat 2 Des 2026: " + bayangan + " WIB")

	// Rashdul kiblat: Matahari tepat di atas Ka'bah (bayangan benda tegak mengarah kiblat).
	// Jdkm(..., "JAMDES") mengembalikan string, jadi diurai dulu dengan strconv.ParseFloat.
	waktu := func(e pt.QiblaEventResult) string {
		j, _ := strconv.ParseFloat(jd.Jdkm(e.Jd, 7, "JAMDES"), 64)
		return jd.Jdkm(e.Jd, 7, "") + " pukul " + mf.Dhhms(j, "HH:MM:SS", 0, "") + " WIB"
	}
	fmt.Println("\nRashdul kiblat 2026 (tahun dari thnM):")
	fmt.Println("  " + waktu(q.Rashdul1))
	fmt.Println("  " + waktu(q.Rashdul2))

	// Kota lain, langsung lewat ArahKiblat.
	var ak pt.ArahKiblat
	fmt.Println("\nArah kiblat (Vincenty) & jarak:")
	for _, k := range []struct {
		nama     string
		lon, lat float64
	}{{"London", -0.1276, 51.5072}, {"New York", -74.006, 40.7128}, {"Tokyo", 139.6917, 35.6895}} {
		arah := ak.ArahQiblaVincenty(k.lon, k.lat, "PtoQ")
		jarak := ak.ArahQiblaVincenty(k.lon, k.lat, "Dist") / 1000
		fmt.Printf("  %-9s %6s°  %s km\n", k.nama, mf.RoundDouble(arah, 2), mf.RoundDouble(jarak, 0))
	}
}
