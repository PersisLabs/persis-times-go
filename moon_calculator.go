package persistimes

import (
	"math"
	"strings"
)

// MoonCalculator: port MoonCalculator (persis_times/lib/src/core/astronomy/moon_function_meeus.dart):
// posisi Bulan (Meeus bab 47, 49, 54). Nilai nol langsung bisa dipakai.
//
// Menyimpan cache bujur/lintang/jarak per (jd, opt) (seperti Dart/Java) sehingga method memakai receiver
// pointer dan nilai MoonCalculator tidak aman dipakai bersamaan dari beberapa goroutine.
type MoonCalculator struct {
	Mf MathFunction
	Sn SunCalculator
	Nt NutationCalculator
	Jd JulianDay
	Dt DynamicalTime

	cacheJdLon  *float64
	cacheOptLon *string
	cacheLon    *float64

	cacheJdLat  *float64
	cacheOptLat *string
	cacheLat    *float64

	cacheJdDist  *float64
	cacheOptDist *string
	cacheDist    *float64
}

// ═══════════════════════════════════════════════════════════════
// ── CACHE ─────────────────────────────────────────────────────
// moonGeocentricLongitude, moonGeocentricLatitude, dan
// moonGeocentricDistance masing-masing hanya bergantung pada `jd`
// (deltaT tidak dipakai dalam rumus, dan optResult/opt mengubah
// hasil akhir -> key cache menyertakan opt).
//
// Method2 lain (RightAscension, Declination, GreenwichHourAngle,
// Elongation, PhaseAngle, IlluminatedFraction, BrightLimbAngle,
// Topocentric*, dst) semuanya memanggil 1 atau lebih dari 3 method
// ini dengan `jd` yang sama dalam satu iterasi -> cache berbasis
// (jd, opt) sudah cukup efektif.
// ═══════════════════════════════════════════════════════════════

// MoonGeocentricLongitude (λ) — DENGAN CACHE.
func (mc *MoonCalculator) MoonGeocentricLongitude(jd float64, deltaT float64, opt string) float64 {
	// ✅ Cek cache dulu
	if mc.cacheJdLon != nil && *mc.cacheJdLon == jd && mc.cacheOptLon != nil && *mc.cacheOptLon == opt && mc.cacheLon != nil {
		return *mc.cacheLon
	}

	t := (jd - 2451545.0) / 36525.0

	// Fundamental arguments (dalam derajat)
	lPrime :=
		218.3164477 +
			481267.88123421*t -
			0.0015786*math.Pow(t, 2) +
			math.Pow(t, 3)/538841 -
			math.Pow(t, 4)/65194000
	d :=
		297.8501921 +
			445267.1114034*t -
			0.0018819*math.Pow(t, 2) +
			math.Pow(t, 3)/545868 -
			math.Pow(t, 4)/113065000
	m :=
		357.5291092 +
			35999.0502909*t -
			0.0001536*math.Pow(t, 2) +
			math.Pow(t, 3)/24490000
	mPrime :=
		134.9633964 +
			477198.8675055*t +
			0.0087414*math.Pow(t, 2) +
			math.Pow(t, 3)/69699 -
			math.Pow(t, 4)/14712000
	f :=
		93.272095 +
			483202.0175233*t -
			0.0036539*math.Pow(t, 2) -
			math.Pow(t, 3)/3526000 +
			math.Pow(t, 4)/863310000
	a1 := 119.75 + 131.849*t
	a2 := 53.09 + 479264.29*t
	a3 := 313.45 + 481266.484*t
	e := 1 - 0.002516*t - 0.0000074*math.Pow(t, 2)

	// Konversi ke radian
	lPrime = mc.Mf.Rad(mc.Mf.Mod(lPrime, 360.0))
	d = mc.Mf.Rad(mc.Mf.Mod(d, 360.0))
	m = mc.Mf.Rad(mc.Mf.Mod(m, 360.0))
	mPrime = mc.Mf.Rad(mc.Mf.Mod(mPrime, 360.0))
	f = mc.Mf.Rad(mc.Mf.Mod(f, 360.0))
	a1 = mc.Mf.Rad(mc.Mf.Mod(a1, 360.0))
	a2 = mc.Mf.Rad(mc.Mf.Mod(a2, 360.0))
	a3 = mc.Mf.Rad(mc.Mf.Mod(a3, 360.0))

	// Perhitungan Longitude (dalam satuan 0.000001 derajat)
	lM := 0.0
	lM += 6288774 * math.Pow(e, 0) * math.Sin(0*d+0*m+1*mPrime+0*f)
	lM += 1274027 * math.Pow(e, 0) * math.Sin(2*d+0*m+-1*mPrime+0*f)
	lM += 658314 * math.Pow(e, 0) * math.Sin(2*d+0*m+0*mPrime+0*f)
	lM += 213618 * math.Pow(e, 0) * math.Sin(0*d+0*m+2*mPrime+0*f)
	lM += -185116 * math.Pow(e, 1) * math.Sin(0*d+1*m+0*mPrime+0*f)
	lM += -114332 * math.Pow(e, 0) * math.Sin(0*d+0*m+0*mPrime+2*f)
	lM += 58793 * math.Pow(e, 0) * math.Sin(2*d+0*m+-2*mPrime+0*f)
	lM += 57066 * math.Pow(e, 1) * math.Sin(2*d+-1*m+-1*mPrime+0*f)
	lM += 53322 * math.Pow(e, 0) * math.Sin(2*d+0*m+1*mPrime+0*f)
	lM += 45758 * math.Pow(e, 1) * math.Sin(2*d+-1*m+0*mPrime+0*f)
	lM += -40923 * math.Pow(e, 1) * math.Sin(0*d+1*m+-1*mPrime+0*f)
	lM += -34720 * math.Pow(e, 0) * math.Sin(1*d+0*m+0*mPrime+0*f)
	lM += -30383 * math.Pow(e, 1) * math.Sin(0*d+1*m+1*mPrime+0*f)
	lM += 15327 * math.Pow(e, 0) * math.Sin(2*d+0*m+0*mPrime+-2*f)
	lM += -12528 * math.Pow(e, 0) * math.Sin(0*d+0*m+1*mPrime+2*f)
	lM += 10980 * math.Pow(e, 0) * math.Sin(0*d+0*m+1*mPrime+-2*f)
	lM += 10675 * math.Pow(e, 0) * math.Sin(4*d+0*m+-1*mPrime+0*f)
	lM += 10034 * math.Pow(e, 0) * math.Sin(0*d+0*m+3*mPrime+0*f)
	lM += 8548 * math.Pow(e, 0) * math.Sin(4*d+0*m+-2*mPrime+0*f)
	lM += -7888 * math.Pow(e, 1) * math.Sin(2*d+1*m+-1*mPrime+0*f)
	lM += -6766 * math.Pow(e, 1) * math.Sin(2*d+1*m+0*mPrime+0*f)
	lM += -5163 * math.Pow(e, 0) * math.Sin(1*d+0*m+-1*mPrime+0*f)
	lM += 4987 * math.Pow(e, 1) * math.Sin(1*d+1*m+0*mPrime+0*f)
	lM += 4036 * math.Pow(e, 1) * math.Sin(2*d+-1*m+1*mPrime+0*f)
	lM += 3994 * math.Pow(e, 0) * math.Sin(2*d+0*m+2*mPrime+0*f)
	lM += 3861 * math.Pow(e, 0) * math.Sin(4*d+0*m+0*mPrime+0*f)
	lM += 3665 * math.Pow(e, 0) * math.Sin(2*d+0*m+-3*mPrime+0*f)
	lM += -2689 * math.Pow(e, 1) * math.Sin(0*d+1*m+-2*mPrime+0*f)
	lM += -2602 * math.Pow(e, 0) * math.Sin(2*d+0*m+-1*mPrime+2*f)
	lM += 2390 * math.Pow(e, 1) * math.Sin(2*d+-1*m+-2*mPrime+0*f)
	lM += -2348 * math.Pow(e, 0) * math.Sin(1*d+0*m+1*mPrime+0*f)
	lM += 2236 * math.Pow(e, 2) * math.Sin(2*d+-2*m+0*mPrime+0*f)
	lM += -2120 * math.Pow(e, 1) * math.Sin(0*d+1*m+2*mPrime+0*f)
	lM += -2069 * math.Pow(e, 2) * math.Sin(0*d+2*m+0*mPrime+0*f)
	lM += 2048 * math.Pow(e, 2) * math.Sin(2*d+-2*m+-1*mPrime+0*f)
	lM += -1773 * math.Pow(e, 0) * math.Sin(2*d+0*m+1*mPrime+-2*f)
	lM += -1595 * math.Pow(e, 0) * math.Sin(2*d+0*m+0*mPrime+2*f)
	lM += 1215 * math.Pow(e, 1) * math.Sin(4*d+-1*m+-1*mPrime+0*f)
	lM += -1110 * math.Pow(e, 0) * math.Sin(0*d+0*m+2*mPrime+2*f)
	lM += -892 * math.Pow(e, 0) * math.Sin(3*d+0*m+-1*mPrime+0*f)
	lM += -810 * math.Pow(e, 1) * math.Sin(2*d+1*m+1*mPrime+0*f)
	lM += 759 * math.Pow(e, 1) * math.Sin(4*d+-1*m+-2*mPrime+0*f)
	lM += -713 * math.Pow(e, 2) * math.Sin(0*d+2*m+-1*mPrime+0*f)
	lM += -700 * math.Pow(e, 2) * math.Sin(2*d+2*m+-1*mPrime+0*f)
	lM += 691 * math.Pow(e, 1) * math.Sin(2*d+1*m+-2*mPrime+0*f)
	lM += 596 * math.Pow(e, 1) * math.Sin(2*d+-1*m+0*mPrime+-2*f)
	lM += 549 * math.Pow(e, 0) * math.Sin(4*d+0*m+1*mPrime+0*f)
	lM += 537 * math.Pow(e, 0) * math.Sin(0*d+0*m+4*mPrime+0*f)
	lM += 520 * math.Pow(e, 1) * math.Sin(4*d+-1*m+0*mPrime+0*f)
	lM += -487 * math.Pow(e, 0) * math.Sin(1*d+0*m+-2*mPrime+0*f)
	lM += -399 * math.Pow(e, 1) * math.Sin(2*d+1*m+0*mPrime+-2*f)
	lM += -381 * math.Pow(e, 0) * math.Sin(0*d+0*m+2*mPrime+-2*f)
	lM += 351 * math.Pow(e, 1) * math.Sin(1*d+1*m+1*mPrime+0*f)
	lM += -340 * math.Pow(e, 0) * math.Sin(3*d+0*m+-2*mPrime+0*f)
	lM += 330 * math.Pow(e, 0) * math.Sin(4*d+0*m+-3*mPrime+0*f)
	lM += 327 * math.Pow(e, 1) * math.Sin(2*d+-1*m+2*mPrime+0*f)
	lM += -323 * math.Pow(e, 2) * math.Sin(0*d+2*m+1*mPrime+0*f)
	lM += 299 * math.Pow(e, 1) * math.Sin(1*d+1*m+-1*mPrime+0*f)
	lM += 294 * math.Pow(e, 0) * math.Sin(2*d+0*m+3*mPrime+0*f)
	// Baris berikut bernilai 0, tetap disertakan untuk konsistensi
	lM += 0 * math.Sin(2*d+0*m+-1*mPrime+-2*f)

	// Tambahan periodik
	lM += (3958*math.Sin(a1) + 1962*math.Sin(lPrime-f) + 318*math.Sin(a2))

	// Longitude geometrik (derajat)
	lMTrue := mc.Mf.Deg(lPrime) + lM/1000000.0
	lMTrue = mc.Mf.Mod(lMTrue, 360.0)

	// Longitude apparent (dengan nutasi)
	lMAppa := lMTrue + mc.Nt.NutationInLongitude(jd)
	lMAppa = mc.Mf.Mod(lMAppa, 360.0)

	var result float64
	switch opt {
	case "", "True":
		result = lMTrue
	case "Appa":
		result = lMAppa
	default:
		result = lMAppa
	}

	// ✅ Simpan ke cache sebelum return
	mc.cacheJdLon = Ptr(jd)
	mc.cacheOptLon = Ptr(opt)
	mc.cacheLon = Ptr(result)
	return result
}

// MoonGeocentricLatitude (β) — DENGAN CACHE.
func (mc *MoonCalculator) MoonGeocentricLatitude(jd float64, deltaT float64, opt string) float64 {
	// ✅ Cek cache dulu
	if mc.cacheJdLat != nil && *mc.cacheJdLat == jd && mc.cacheOptLat != nil && *mc.cacheOptLat == opt && mc.cacheLat != nil {
		return *mc.cacheLat
	}

	t := (jd - 2451545.0) / 36525.0

	// Fundamental arguments
	lPrime :=
		218.3164477 +
			481267.88123421*t -
			0.0015786*math.Pow(t, 2) +
			math.Pow(t, 3)/538841 -
			math.Pow(t, 4)/65194000
	d :=
		297.8501921 +
			445267.1114034*t -
			0.0018819*math.Pow(t, 2) +
			math.Pow(t, 3)/545868 -
			math.Pow(t, 4)/113065000
	m :=
		357.5291092 +
			35999.0502909*t -
			0.0001536*math.Pow(t, 2) +
			math.Pow(t, 3)/24490000
	mPrime :=
		134.9633964 +
			477198.8675055*t +
			0.0087414*math.Pow(t, 2) +
			math.Pow(t, 3)/69699 -
			math.Pow(t, 4)/14712000
	f :=
		93.272095 +
			483202.0175233*t -
			0.0036539*math.Pow(t, 2) -
			math.Pow(t, 3)/3526000 +
			math.Pow(t, 4)/863310000
	a1 := 119.75 + 131.849*t
	a2 := 53.09 + 479264.29*t
	a3 := 313.45 + 481266.484*t
	e := 1 - 0.002516*t - 0.0000074*math.Pow(t, 2)

	// Konversi ke radian
	lPrime = mc.Mf.Rad(mc.Mf.Mod(lPrime, 360.0))
	d = mc.Mf.Rad(mc.Mf.Mod(d, 360.0))
	m = mc.Mf.Rad(mc.Mf.Mod(m, 360.0))
	mPrime = mc.Mf.Rad(mc.Mf.Mod(mPrime, 360.0))
	f = mc.Mf.Rad(mc.Mf.Mod(f, 360.0))
	a1 = mc.Mf.Rad(mc.Mf.Mod(a1, 360.0))
	a2 = mc.Mf.Rad(mc.Mf.Mod(a2, 360.0))
	a3 = mc.Mf.Rad(mc.Mf.Mod(a3, 360.0))

	// Perhitungan Latitude (dalam satuan 0.000001 derajat)
	bM := 0.0
	bM += 5128122 * math.Pow(e, 0) * math.Sin(0*d+0*m+0*mPrime+1*f)
	bM += 280602 * math.Pow(e, 0) * math.Sin(0*d+0*m+1*mPrime+1*f)
	bM += 277693 * math.Pow(e, 0) * math.Sin(0*d+0*m+1*mPrime+-1*f)
	bM += 173237 * math.Pow(e, 0) * math.Sin(2*d+0*m+0*mPrime+-1*f)
	bM += 55413 * math.Pow(e, 0) * math.Sin(2*d+0*m+-1*mPrime+1*f)
	bM += 46271 * math.Pow(e, 0) * math.Sin(2*d+0*m+-1*mPrime+-1*f)
	bM += 32573 * math.Pow(e, 0) * math.Sin(2*d+0*m+0*mPrime+1*f)
	bM += 17198 * math.Pow(e, 0) * math.Sin(0*d+0*m+2*mPrime+1*f)
	bM += 9266 * math.Pow(e, 0) * math.Sin(2*d+0*m+1*mPrime+-1*f)
	bM += 8822 * math.Pow(e, 0) * math.Sin(0*d+0*m+2*mPrime+-1*f)
	bM += 8216 * math.Pow(e, 1) * math.Sin(2*d+-1*m+0*mPrime+-1*f)
	bM += 4324 * math.Pow(e, 0) * math.Sin(2*d+0*m+-2*mPrime+-1*f)
	bM += 4200 * math.Pow(e, 0) * math.Sin(2*d+0*m+1*mPrime+1*f)
	bM += -3359 * math.Pow(e, 1) * math.Sin(2*d+1*m+0*mPrime+-1*f)
	bM += 2463 * math.Pow(e, 1) * math.Sin(2*d+-1*m+-1*mPrime+1*f)
	bM += 2211 * math.Pow(e, 1) * math.Sin(2*d+-1*m+0*mPrime+1*f)
	bM += 2065 * math.Pow(e, 1) * math.Sin(2*d+-1*m+-1*mPrime+-1*f)
	bM += -1870 * math.Pow(e, 1) * math.Sin(0*d+1*m+-1*mPrime+-1*f)
	bM += 1828 * math.Pow(e, 0) * math.Sin(4*d+0*m+-1*mPrime+-1*f)
	bM += -1794 * math.Pow(e, 1) * math.Sin(0*d+1*m+0*mPrime+1*f)
	bM += -1749 * math.Pow(e, 0) * math.Sin(0*d+0*m+0*mPrime+3*f)
	bM += -1565 * math.Pow(e, 1) * math.Sin(0*d+1*m+-1*mPrime+1*f)
	bM += -1491 * math.Pow(e, 0) * math.Sin(1*d+0*m+0*mPrime+1*f)
	bM += -1475 * math.Pow(e, 1) * math.Sin(0*d+1*m+1*mPrime+1*f)
	bM += -1410 * math.Pow(e, 1) * math.Sin(0*d+1*m+1*mPrime+-1*f)
	bM += -1344 * math.Pow(e, 1) * math.Sin(0*d+1*m+0*mPrime+-1*f)
	bM += -1335 * math.Pow(e, 0) * math.Sin(1*d+0*m+0*mPrime+-1*f)
	bM += 1107 * math.Pow(e, 0) * math.Sin(0*d+0*m+3*mPrime+1*f)
	bM += 1021 * math.Pow(e, 0) * math.Sin(4*d+0*m+0*mPrime+-1*f)
	bM += 833 * math.Pow(e, 0) * math.Sin(4*d+0*m+-1*mPrime+1*f)
	bM += 777 * math.Pow(e, 0) * math.Sin(0*d+0*m+1*mPrime+-3*f)
	bM += 671 * math.Pow(e, 0) * math.Sin(4*d+0*m+-2*mPrime+1*f)
	bM += 607 * math.Pow(e, 0) * math.Sin(2*d+0*m+0*mPrime+-3*f)
	bM += 596 * math.Pow(e, 0) * math.Sin(2*d+0*m+2*mPrime+-1*f)
	bM += 491 * math.Pow(e, 1) * math.Sin(2*d+-1*m+1*mPrime+-1*f)
	bM += -451 * math.Pow(e, 0) * math.Sin(2*d+0*m+-2*mPrime+1*f)
	bM += 439 * math.Pow(e, 0) * math.Sin(0*d+0*m+3*mPrime+-1*f)
	bM += 422 * math.Pow(e, 0) * math.Sin(2*d+0*m+2*mPrime+1*f)
	bM += 421 * math.Pow(e, 0) * math.Sin(2*d+0*m+-3*mPrime+-1*f)
	bM += -366 * math.Pow(e, 1) * math.Sin(2*d+1*m+-1*mPrime+1*f)
	bM += -351 * math.Pow(e, 1) * math.Sin(2*d+1*m+0*mPrime+1*f)
	bM += 331 * math.Pow(e, 0) * math.Sin(4*d+0*m+0*mPrime+1*f)
	bM += 315 * math.Pow(e, 1) * math.Sin(2*d+-1*m+1*mPrime+1*f)
	bM += 302 * math.Pow(e, 2) * math.Sin(2*d+-2*m+0*mPrime+-1*f)
	bM += -283 * math.Pow(e, 0) * math.Sin(0*d+0*m+1*mPrime+3*f)
	bM += -229 * math.Pow(e, 1) * math.Sin(2*d+1*m+1*mPrime+-1*f)
	bM += 223 * math.Pow(e, 1) * math.Sin(1*d+1*m+0*mPrime+-1*f)
	bM += 223 * math.Pow(e, 1) * math.Sin(1*d+1*m+0*mPrime+1*f)
	bM += -220 * math.Pow(e, 1) * math.Sin(0*d+1*m+-2*mPrime+-1*f)
	bM += -220 * math.Pow(e, 1) * math.Sin(2*d+1*m+-1*mPrime+-1*f)
	bM += -185 * math.Pow(e, 0) * math.Sin(1*d+0*m+1*mPrime+1*f)
	bM += 181 * math.Pow(e, 1) * math.Sin(2*d+-1*m+-2*mPrime+-1*f)
	bM += -177 * math.Pow(e, 1) * math.Sin(0*d+1*m+2*mPrime+1*f)
	bM += 176 * math.Pow(e, 0) * math.Sin(4*d+0*m+-2*mPrime+-1*f)
	bM += 166 * math.Pow(e, 1) * math.Sin(4*d+-1*m+-1*mPrime+-1*f)
	bM += -164 * math.Pow(e, 0) * math.Sin(1*d+0*m+1*mPrime+-1*f)
	bM += 132 * math.Pow(e, 0) * math.Sin(4*d+0*m+1*mPrime+-1*f)
	bM += -119 * math.Pow(e, 0) * math.Sin(1*d+0*m+-1*mPrime+-1*f)
	bM += 115 * math.Pow(e, 1) * math.Sin(4*d+-1*m+0*mPrime+-1*f)
	bM += 107 * math.Pow(e, 2) * math.Sin(2*d+-2*m+0*mPrime+1*f)

	// Tambahan periodik
	bM +=
		(-2235*math.Sin(lPrime) +
			382*math.Sin(a3) +
			175*math.Sin(a1-f) +
			175*math.Sin(a1+f) +
			127*math.Sin(lPrime-mPrime) -
			115*math.Sin(lPrime+mPrime))

	bM = bM / 1000000.0

	var result float64
	switch opt {
	case "", "True":
		result = bM
	case "Appa":
		result = bM
	default:
		result = bM
	}

	// ✅ Simpan ke cache sebelum return
	mc.cacheJdLat = Ptr(jd)
	mc.cacheOptLat = Ptr(opt)
	mc.cacheLat = Ptr(result)
	return result
}

// MoonGeocentricDistance (r) — DENGAN CACHE.
// optResult: "KM" (bawaan), "AU", atau "ER" (spasi diabaikan, huruf bebas).
// Default Dart: optResult "" (= KM; parameter bernama `{String optResult}`).
func (mc *MoonCalculator) MoonGeocentricDistance(jd float64, optResult string) float64 {
	cleanOpt := strings.ToUpper(strings.ReplaceAll(optResult, " ", ""))

	// ✅ Cek cache dulu
	if mc.cacheJdDist != nil && *mc.cacheJdDist == jd && mc.cacheOptDist != nil && *mc.cacheOptDist == cleanOpt && mc.cacheDist != nil {
		return *mc.cacheDist
	}

	t := (jd - 2451545.0) / 36525.0

	// Fundamental arguments
	lPrime :=
		218.3164477 +
			481267.88123421*t -
			0.0015786*math.Pow(t, 2) +
			math.Pow(t, 3)/538841 -
			math.Pow(t, 4)/65194000
	d :=
		297.8501921 +
			445267.1114034*t -
			0.0018819*math.Pow(t, 2) +
			math.Pow(t, 3)/545868 -
			math.Pow(t, 4)/113065000
	m :=
		357.5291092 +
			35999.0502909*t -
			0.0001536*math.Pow(t, 2) +
			math.Pow(t, 3)/24490000
	mPrime :=
		134.9633964 +
			477198.8675055*t +
			0.0087414*math.Pow(t, 2) +
			math.Pow(t, 3)/69699 -
			math.Pow(t, 4)/14712000
	f :=
		93.272095 +
			483202.0175233*t -
			0.0036539*math.Pow(t, 2) -
			math.Pow(t, 3)/3526000 +
			math.Pow(t, 4)/863310000
	a1 := 119.75 + 131.849*t
	a2 := 53.09 + 479264.29*t
	a3 := 313.45 + 481266.484*t
	e := 1 - 0.002516*t - 0.0000074*math.Pow(t, 2)

	// Konversi ke radian
	lPrime = mc.Mf.Rad(mc.Mf.Mod(lPrime, 360.0))
	d = mc.Mf.Rad(mc.Mf.Mod(d, 360.0))
	m = mc.Mf.Rad(mc.Mf.Mod(m, 360.0))
	mPrime = mc.Mf.Rad(mc.Mf.Mod(mPrime, 360.0))
	f = mc.Mf.Rad(mc.Mf.Mod(f, 360.0))
	a1 = mc.Mf.Rad(mc.Mf.Mod(a1, 360.0))
	a2 = mc.Mf.Rad(mc.Mf.Mod(a2, 360.0))
	a3 = mc.Mf.Rad(mc.Mf.Mod(a3, 360.0))

	// Perhitungan Distance (dalam satuan 0.001 km)
	rM := 0.0
	rM += -20905355 * math.Pow(e, 0) * math.Cos(0*d+0*m+1*mPrime+0*f)
	rM += -3699111 * math.Pow(e, 0) * math.Cos(2*d+0*m+-1*mPrime+0*f)
	rM += -2955968 * math.Pow(e, 0) * math.Cos(2*d+0*m+0*mPrime+0*f)
	rM += -569925 * math.Pow(e, 0) * math.Cos(0*d+0*m+2*mPrime+0*f)
	rM += 48888 * math.Pow(e, 1) * math.Cos(0*d+1*m+0*mPrime+0*f)
	rM += -3149 * math.Pow(e, 0) * math.Cos(0*d+0*m+0*mPrime+2*f)
	rM += 246158 * math.Pow(e, 0) * math.Cos(2*d+0*m+-2*mPrime+0*f)
	rM += -152138 * math.Pow(e, 1) * math.Cos(2*d+-1*m+-1*mPrime+0*f)
	rM += -170733 * math.Pow(e, 0) * math.Cos(2*d+0*m+1*mPrime+0*f)
	rM += -204586 * math.Pow(e, 1) * math.Cos(2*d+-1*m+0*mPrime+0*f)
	rM += -129620 * math.Pow(e, 1) * math.Cos(0*d+1*m+-1*mPrime+0*f)
	rM += 108743 * math.Pow(e, 0) * math.Cos(1*d+0*m+0*mPrime+0*f)
	rM += 104755 * math.Pow(e, 1) * math.Cos(0*d+1*m+1*mPrime+0*f)
	rM += 10321 * math.Pow(e, 0) * math.Cos(2*d+0*m+0*mPrime+-2*f)
	rM += 0 * math.Cos(0*d+0*m+1*mPrime+2*f)
	rM += 79661 * math.Pow(e, 0) * math.Cos(0*d+0*m+1*mPrime+-2*f)
	rM += -34782 * math.Pow(e, 0) * math.Cos(4*d+0*m+-1*mPrime+0*f)
	rM += -23210 * math.Pow(e, 0) * math.Cos(0*d+0*m+3*mPrime+0*f)
	rM += -21636 * math.Pow(e, 0) * math.Cos(4*d+0*m+-2*mPrime+0*f)
	rM += 24208 * math.Pow(e, 1) * math.Cos(2*d+1*m+-1*mPrime+0*f)
	rM += 30824 * math.Pow(e, 1) * math.Cos(2*d+1*m+0*mPrime+0*f)
	rM += -8379 * math.Pow(e, 0) * math.Cos(1*d+0*m+-1*mPrime+0*f)
	rM += -16675 * math.Pow(e, 1) * math.Cos(1*d+1*m+0*mPrime+0*f)
	rM += -12831 * math.Pow(e, 1) * math.Cos(2*d+-1*m+1*mPrime+0*f)
	rM += -10445 * math.Pow(e, 0) * math.Cos(2*d+0*m+2*mPrime+0*f)
	rM += -11650 * math.Pow(e, 0) * math.Cos(4*d+0*m+0*mPrime+0*f)
	rM += 14403 * math.Pow(e, 0) * math.Cos(2*d+0*m+-3*mPrime+0*f)
	rM += -7003 * math.Pow(e, 1) * math.Cos(0*d+1*m+-2*mPrime+0*f)
	rM += 0 * math.Cos(2*d+0*m+-1*mPrime+2*f)
	rM += 10056 * math.Pow(e, 1) * math.Cos(2*d+-1*m+-2*mPrime+0*f)
	rM += 6322 * math.Pow(e, 0) * math.Cos(1*d+0*m+1*mPrime+0*f)
	rM += -9884 * math.Pow(e, 2) * math.Cos(2*d+-2*m+0*mPrime+0*f)
	rM += 5751 * math.Pow(e, 1) * math.Cos(0*d+1*m+2*mPrime+0*f)
	rM += 0 * math.Cos(0*d+2*m+0*mPrime+0*f)
	rM += -4950 * math.Pow(e, 2) * math.Cos(2*d+-2*m+-1*mPrime+0*f)
	rM += 4130 * math.Pow(e, 0) * math.Cos(2*d+0*m+1*mPrime+-2*f)
	rM += 0 * math.Cos(2*d+0*m+0*mPrime+2*f)
	rM += -3958 * math.Pow(e, 1) * math.Cos(4*d+-1*m+-1*mPrime+0*f)
	rM += 0 * math.Cos(0*d+0*m+2*mPrime+2*f)
	rM += 3258 * math.Pow(e, 0) * math.Cos(3*d+0*m+-1*mPrime+0*f)
	rM += 2616 * math.Pow(e, 1) * math.Cos(2*d+1*m+1*mPrime+0*f)
	rM += -1897 * math.Pow(e, 1) * math.Cos(4*d+-1*m+-2*mPrime+0*f)
	rM += -2117 * math.Pow(e, 2) * math.Cos(0*d+2*m+-1*mPrime+0*f)
	rM += 2354 * math.Pow(e, 2) * math.Cos(2*d+2*m+-1*mPrime+0*f)
	rM += 0 * math.Cos(2*d+1*m+-2*mPrime+0*f)
	rM += 0 * math.Cos(2*d+-1*m+0*mPrime+-2*f)
	rM += -1423 * math.Pow(e, 0) * math.Cos(4*d+0*m+1*mPrime+0*f)
	rM += -1117 * math.Pow(e, 0) * math.Cos(0*d+0*m+4*mPrime+0*f)
	rM += -1571 * math.Pow(e, 1) * math.Cos(4*d+-1*m+0*mPrime+0*f)
	rM += -1739 * math.Pow(e, 0) * math.Cos(1*d+0*m+-2*mPrime+0*f)
	rM += 0 * math.Cos(2*d+1*m+0*mPrime+-2*f)
	rM += -4421 * math.Pow(e, 0) * math.Cos(0*d+0*m+2*mPrime+-2*f)
	rM += 0 * math.Cos(1*d+1*m+1*mPrime+0*f)
	rM += 0 * math.Cos(3*d+0*m+-2*mPrime+0*f)
	rM += 0 * math.Cos(4*d+0*m+-3*mPrime+0*f)
	rM += 0 * math.Cos(2*d+-1*m+2*mPrime+0*f)
	rM += 1165 * math.Pow(e, 2) * math.Cos(0*d+2*m+1*mPrime+0*f)
	rM += 0 * math.Cos(1*d+1*m+-1*mPrime+0*f)
	rM += 0 * math.Cos(2*d+0*m+3*mPrime+0*f)
	rM += 8752 * math.Pow(e, 0) * math.Cos(2*d+0*m+-1*mPrime+-2*f)

	// Jarak dalam km
	rM = 385000.56 + rM/1000.0

	// Pemilihan hasil
	var result float64
	switch cleanOpt {
	case "AU":
		result = rM / 149597870.7
	case "KM":
		result = rM
	case "ER":
		result = rM / 6371.0
	default:
		result = rM
	}

	// ✅ Simpan ke cache sebelum return
	mc.cacheJdDist = Ptr(jd)
	mc.cacheOptDist = Ptr(cleanOpt)
	mc.cacheDist = Ptr(result)
	return result
}

// MoonGeocentricRightAscension: asensiorekta geosentrik Bulan.
func (mc *MoonCalculator) MoonGeocentricRightAscension(jd float64, deltaT float64) float64 {
	lmbd := mc.MoonGeocentricLongitude(jd, deltaT, "Appa")
	beta := mc.MoonGeocentricLatitude(jd, deltaT, "Appa")
	epsln := mc.Nt.ObliquityOfEcliptic(jd)

	alpha := mc.Mf.Mod(
		mc.Mf.Deg(
			math.Atan2(
				math.Sin(mc.Mf.Rad(lmbd))*math.Cos(mc.Mf.Rad(epsln))-
					math.Tan(mc.Mf.Rad(beta))*math.Sin(mc.Mf.Rad(epsln)),
				math.Cos(mc.Mf.Rad(lmbd)),
			),
		),
		360.0,
	)
	return alpha
}

// MoonGeocentricDeclination: deklinasi geosentrik Bulan.
func (mc *MoonCalculator) MoonGeocentricDeclination(jd float64, deltaT float64) float64 {
	lmbd := mc.MoonGeocentricLongitude(jd, deltaT, "Appa")
	beta := mc.MoonGeocentricLatitude(jd, deltaT, "Appa")
	epsln := mc.Nt.ObliquityOfEcliptic(jd)

	delta := mc.Mf.Deg(
		math.Asin(
			math.Sin(mc.Mf.Rad(beta))*math.Cos(mc.Mf.Rad(epsln)) +
				math.Cos(mc.Mf.Rad(beta))*math.Sin(mc.Mf.Rad(epsln))*math.Sin(mc.Mf.Rad(lmbd)),
		),
	)
	return delta
}

func (mc *MoonCalculator) MoonGeocentricGreenwichHourAngle(jd float64, deltaT float64) float64 {
	gast := mc.Sn.GreenwichApparentSiderialTime(jd, deltaT)
	alpha := mc.MoonGeocentricRightAscension(jd, deltaT)
	gha := mc.Mf.Mod(gast-alpha, 360)
	return gha
}

func (mc *MoonCalculator) MoonGeocentricLocalHourAngel(jd float64, deltaT float64, gLon float64) float64 {
	gast := mc.Sn.GreenwichApparentSiderialTime(jd, deltaT)
	alpha := mc.MoonGeocentricRightAscension(jd, deltaT)
	lhaFK5 := mc.Mf.Mod(gast+gLon-alpha, 360)
	return lhaFK5
}

func (mc *MoonCalculator) MoonGeocentricAzimuth(jd float64, deltaT float64, gLon float64, gLat float64) float64 {
	lha := mc.MoonGeocentricLocalHourAngel(jd, deltaT, gLon)
	dec := mc.MoonGeocentricDeclination(jd, deltaT)
	azm := mc.Mf.Mod(
		mc.Mf.Deg(
			math.Atan2(
				math.Sin(mc.Mf.Rad(lha)),
				math.Cos(mc.Mf.Rad(lha))*math.Sin(mc.Mf.Rad(gLat))-
					math.Tan(mc.Mf.Rad(dec))*math.Cos(mc.Mf.Rad(gLat)),
			),
		)+
			180,
		360,
	)
	return azm
}

func (mc *MoonCalculator) MoonGeocentricAltitude(jd float64, deltaT float64, gLon float64, gLat float64) float64 {
	lha := mc.MoonGeocentricLocalHourAngel(jd, deltaT, gLon)
	dec := mc.MoonGeocentricDeclination(jd, deltaT)
	alt := mc.Mf.Deg(
		math.Asin(
			math.Sin(mc.Mf.Rad(gLat))*math.Sin(mc.Mf.Rad(dec)) +
				math.Cos(mc.Mf.Rad(gLat))*math.Cos(mc.Mf.Rad(dec))*math.Cos(mc.Mf.Rad(lha)),
		),
	)
	return alt
}

// MoonEquatorialHorizontalParallax: paralaks horizontal ekuatorial Bulan.
func (mc *MoonCalculator) MoonEquatorialHorizontalParallax(jd float64, deltaT float64) float64 {
	distance := mc.MoonGeocentricDistance(jd, "KM")
	pi := mc.Mf.Deg(math.Asin(6378.14 / distance))
	return pi
}

func (mc *MoonCalculator) MoonGeocentricSemidiameter(jd float64, deltaT float64) float64 {
	k := 0.272481
	pi := mc.MoonEquatorialHorizontalParallax(jd, deltaT)
	s := mc.Mf.Deg(math.Asin(k * math.Sin(mc.Mf.Rad(pi))))
	return s
}

func (mc *MoonCalculator) MoonSunGeocentricElongation(jd float64, deltaT float64) float64 {
	deltaSun := mc.Sn.SunGeocentricDeclination(jd, deltaT)
	alphaSun := mc.Sn.SunGeocentricRightAscension(jd, deltaT)
	deltaMoon := mc.MoonGeocentricDeclination(jd, deltaT)
	alphaMoon := mc.MoonGeocentricRightAscension(jd, deltaT)

	d := mc.Mf.Deg(
		math.Acos(
			math.Sin(mc.Mf.Rad(deltaSun))*math.Sin(mc.Mf.Rad(deltaMoon)) +
				math.Cos(mc.Mf.Rad(deltaSun))*
					math.Cos(mc.Mf.Rad(deltaMoon))*
					math.Cos(mc.Mf.Rad(alphaSun-alphaMoon)),
		),
	)
	return d
}

func (mc *MoonCalculator) MoonGeocentricPhaseAngle(jd float64, deltaT float64) float64 {
	rSun := mc.Sn.SunGeocentricDistance(jd, "KM")
	rMoon := mc.MoonGeocentricDistance(jd, "KM")
	d := mc.MoonSunGeocentricElongation(jd, deltaT)
	i := mc.Mf.Deg(
		math.Atan2(rSun*math.Sin(mc.Mf.Rad(d)), rMoon-rSun*math.Cos(mc.Mf.Rad(d))),
	)
	return i
}

func (mc *MoonCalculator) MoonGeocentricDiskIlluminatedFraction(jd float64, deltaT float64) float64 {
	rSun := mc.Sn.SunGeocentricDistance(jd, "KM")
	rMoon := mc.MoonGeocentricDistance(jd, "KM")
	d := mc.MoonSunGeocentricElongation(jd, deltaT)
	i := mc.Mf.Deg(
		math.Atan2(rSun*math.Sin(mc.Mf.Rad(d)), rMoon-rSun*math.Cos(mc.Mf.Rad(d))),
	)
	k := ((1 + math.Cos(mc.Mf.Rad(i))) / 2) * 100
	return k
}

func (mc *MoonCalculator) MoonGeocentricBrightLimbAngle(jd float64, deltaT float64) float64 {
	deltaSun := mc.Sn.SunGeocentricDeclination(jd, deltaT)
	alphaSun := mc.Sn.SunGeocentricRightAscension(jd, deltaT)
	deltaMoon := mc.MoonGeocentricDeclination(jd, deltaT)
	alphaMoon := mc.MoonGeocentricRightAscension(jd, deltaT)

	x := mc.Mf.Mod(
		mc.Mf.Deg(
			math.Atan2(
				math.Cos(mc.Mf.Rad(deltaSun))*math.Sin(mc.Mf.Rad(alphaSun-alphaMoon)),
				math.Sin(mc.Mf.Rad(deltaSun))*math.Cos(mc.Mf.Rad(deltaMoon))-
					math.Cos(mc.Mf.Rad(deltaSun))*
						math.Sin(mc.Mf.Rad(deltaMoon))*
						math.Cos(mc.Mf.Rad(alphaSun-alphaMoon)),
			),
		),
		360,
	)
	return x
}

func (mc *MoonCalculator) TermN(jd float64, deltaT float64, gLon float64, gLat float64, elev float64) float64 {
	lambda := mc.MoonGeocentricLongitude(jd, deltaT, "Appa")
	beta := mc.MoonGeocentricLatitude(jd, deltaT, "Appa")
	thta := mc.Sn.LocalApparentSiderialTime(jd, deltaT, gLon)
	x := mc.Sn.TermX(gLat, elev)
	phi := mc.MoonEquatorialHorizontalParallax(jd, deltaT)

	n :=
		math.Cos(mc.Mf.Rad(lambda))*math.Cos(mc.Mf.Rad(beta)) -
			x*math.Sin(mc.Mf.Rad(phi))*math.Cos(mc.Mf.Rad(thta))
	return n
}

func (mc *MoonCalculator) ParallaxInTheMoonRightAscension(jd float64, deltaT float64, gLon float64, gLat float64, elev float64) float64 {
	x := mc.Sn.TermX(gLat, elev)
	phi := mc.MoonEquatorialHorizontalParallax(jd, deltaT)
	ha := mc.MoonGeocentricLocalHourAngel(jd, deltaT, gLon)
	dec := mc.MoonGeocentricDeclination(jd, deltaT)

	dAlpha := mc.Mf.Deg(
		math.Atan2(
			-x*math.Sin(mc.Mf.Rad(phi))*math.Sin(mc.Mf.Rad(ha)),
			math.Cos(mc.Mf.Rad(dec))-x*math.Sin(mc.Mf.Rad(phi))*math.Cos(mc.Mf.Rad(ha)),
		),
	)
	return dAlpha
}

func (mc *MoonCalculator) AtmosphericRefractionFromApparentAltitude(apparentAltitude float64, pres float64, temp float64) float64 {
	h := apparentAltitude
	P := pres
	T := temp

	return (1/math.Tan(mc.Mf.Rad(h+7.31/(h+4.4)))*P/1010*283/(273+T) +
		0.0013515216737560731) /
		60
}

func (mc *MoonCalculator) ParallaxInTheMoonAltitude(jd float64, deltaT float64, gLon float64, gLat float64, elev float64) float64 {
	h := mc.MoonGeocentricAltitude(jd, deltaT, gLon, gLat)
	y := mc.Sn.TermY(gLat, elev)
	x := mc.Sn.TermX(gLat, elev)
	phi := mc.MoonEquatorialHorizontalParallax(jd, deltaT)

	par := mc.Mf.Deg(
		math.Asin(math.Sqrt(y*y+x*x) * math.Sin(mc.Mf.Rad(phi)) * math.Cos(mc.Mf.Rad(h))),
	)
	return par
}

func (mc *MoonCalculator) MoonTopocentricLongitude(jd float64, deltaT float64, gLon float64, gLat float64, elev float64) float64 {
	lmbd := mc.MoonGeocentricLongitude(jd, deltaT, "Appa")
	beta := mc.MoonGeocentricLatitude(jd, deltaT, "Appa")
	phi := mc.MoonEquatorialHorizontalParallax(jd, deltaT)
	thta := mc.Sn.LocalApparentSiderialTime(jd, deltaT, gLon)
	eps := mc.Nt.ObliquityOfEcliptic(jd)
	x := mc.Sn.TermX(gLat, elev)
	y := mc.Sn.TermY(gLat, elev)
	n := mc.TermN(jd, deltaT, gLon, gLat, elev)

	lmbdP := mc.Mf.Mod(
		mc.Mf.Deg(
			math.Atan2(
				(math.Sin(mc.Mf.Rad(lmbd))*math.Cos(mc.Mf.Rad(beta))-
					math.Sin(mc.Mf.Rad(phi))*
						(y*math.Sin(mc.Mf.Rad(eps))+
							x*math.Cos(mc.Mf.Rad(eps))*math.Sin(mc.Mf.Rad(thta)))),
				n,
			),
		),
		360,
	)

	return lmbdP
}

func (mc *MoonCalculator) MoonTopocentricLatitude(jd float64, deltaT float64, gLon float64, gLat float64, elev float64) float64 {
	lmbdP := mc.MoonTopocentricLongitude(jd, deltaT, gLon, gLat, elev)
	beta := mc.MoonGeocentricLatitude(jd, deltaT, "Appa")
	phi := mc.MoonEquatorialHorizontalParallax(jd, deltaT)
	thta := mc.Sn.LocalApparentSiderialTime(jd, deltaT, gLon)
	eps := mc.Nt.ObliquityOfEcliptic(jd)
	x := mc.Sn.TermX(gLat, elev)
	y := mc.Sn.TermY(gLat, elev)
	n := mc.TermN(jd, deltaT, gLon, gLat, elev)

	betaP := mc.Mf.Deg(
		math.Atan(
			math.Cos(mc.Mf.Rad(lmbdP)) *
				(math.Sin(mc.Mf.Rad(beta)) -
					math.Sin(mc.Mf.Rad(phi))*
						(y*math.Cos(mc.Mf.Rad(eps))-
							x*math.Sin(mc.Mf.Rad(eps))*math.Sin(mc.Mf.Rad(thta)))) /
				n,
		),
	)

	return betaP
}

func (mc *MoonCalculator) MoonTopocentricRightAscension(jd float64, deltaT float64, gLon float64, gLat float64, elev float64) float64 {
	alpha := mc.MoonGeocentricRightAscension(jd, deltaT)
	dAlph := mc.ParallaxInTheMoonRightAscension(jd, deltaT, gLon, gLat, elev)
	alphP := alpha + dAlph
	return alphP
}

func (mc *MoonCalculator) MoonTopocentricDeclination(jd float64, deltaT float64, gLon float64, gLat float64, elev float64) float64 {
	dec := mc.MoonGeocentricDeclination(jd, deltaT)
	y := mc.Sn.TermY(gLat, elev)
	x := mc.Sn.TermX(gLat, elev)
	phi := mc.MoonEquatorialHorizontalParallax(jd, deltaT)
	dAlph := mc.ParallaxInTheMoonRightAscension(jd, deltaT, gLon, gLat, elev)
	ha := mc.MoonGeocentricLocalHourAngel(jd, deltaT, gLon)

	dltaP := mc.Mf.Deg(
		math.Atan2(
			(math.Sin(mc.Mf.Rad(dec))-y*math.Sin(mc.Mf.Rad(phi)))*math.Cos(mc.Mf.Rad(dAlph)),
			math.Cos(mc.Mf.Rad(dec))-x*math.Sin(mc.Mf.Rad(phi))*math.Cos(mc.Mf.Rad(ha)),
		),
	)
	return dltaP
}

func (mc *MoonCalculator) MoonTopocentricGreenwichHourAngle(jd float64, deltaT float64, gLon float64, gLat float64, elev float64) float64 {
	gast := mc.Sn.GreenwichApparentSiderialTime(jd, deltaT)
	alph := mc.MoonTopocentricRightAscension(jd, deltaT, gLon, gLat, elev)
	gha := mc.Mf.Mod(gast-alph, 360.0)
	return gha
}

func (mc *MoonCalculator) MoonTopocentricLocalHourAngel(jd float64, deltaT float64, gLon float64, gLat float64, elev float64) float64 {
	lha := mc.MoonGeocentricLocalHourAngel(jd, deltaT, gLon)
	dAlph := mc.ParallaxInTheMoonRightAscension(jd, deltaT, gLon, gLat, elev)
	lhaP := lha - dAlph
	return lhaP
}

func (mc *MoonCalculator) MoonTopocentricSemidiameter(jd float64, deltaT float64, gLon float64, gLat float64, elev float64) float64 {
	lmbdP := mc.MoonTopocentricLongitude(jd, deltaT, gLon, gLat, elev)
	betaP := mc.MoonTopocentricLatitude(jd, deltaT, gLon, gLat, elev)
	s := mc.MoonGeocentricSemidiameter(jd, deltaT)
	n := mc.TermN(jd, deltaT, gLon, gLat, elev)

	sP := mc.Mf.Deg(
		math.Asin(math.Cos(mc.Mf.Rad(lmbdP)) * math.Cos(mc.Mf.Rad(betaP)) * math.Sin(mc.Mf.Rad(s)) / n),
	)
	return sP
}

func (mc *MoonCalculator) MoonTopocentricAzimuth(jd float64, deltaT float64, gLon float64, gLat float64, elev float64) float64 {
	lhaP := mc.MoonTopocentricLocalHourAngel(jd, deltaT, gLon, gLat, elev)
	dltP := mc.MoonTopocentricDeclination(jd, deltaT, gLon, gLat, elev)

	azmP := mc.Mf.Mod(
		mc.Mf.Deg(
			math.Atan2(
				math.Sin(mc.Mf.Rad(lhaP)),
				math.Cos(mc.Mf.Rad(lhaP))*math.Sin(mc.Mf.Rad(gLat))-
					math.Tan(mc.Mf.Rad(dltP))*math.Cos(mc.Mf.Rad(gLat)),
			),
		)+
			180,
		360,
	)

	return azmP
}

func (mc *MoonCalculator) MoonTopocentricAltitude(jd float64, deltaT float64, gLon float64, gLat float64, elev float64, pres float64, temp float64, opt string) float64 {
	dec := mc.MoonTopocentricDeclination(jd, deltaT, gLon, gLat, elev)
	lHA := mc.MoonTopocentricLocalHourAngel(jd, deltaT, gLon, gLat, elev)

	htc := mc.Mf.Deg(
		math.Asin(
			math.Sin(mc.Mf.Rad(gLat))*math.Sin(mc.Mf.Rad(dec)) +
				math.Cos(mc.Mf.Rad(gLat))*math.Cos(mc.Mf.Rad(dec))*math.Cos(mc.Mf.Rad(lHA)),
		),
	)

	dip := 1.75 / 60 * math.Sqrt(elev)
	sdc := mc.MoonTopocentricSemidiameter(jd, deltaT, gLon, gLat, elev)

	htu := htc + sdc
	htl := htc - sdc

	rhtu := mc.Sn.AtmosphericRefractionFromAirlessAltitude(htu, pres, temp)
	rhtc := mc.Sn.AtmosphericRefractionFromAirlessAltitude(htc, pres, temp)
	rhtl := mc.Sn.AtmosphericRefractionFromAirlessAltitude(htl, pres, temp)

	htau := htu + rhtu
	htac := htc + rhtc
	htal := htl + rhtl

	htoc := htac + dip
	htou := htau + dip
	htol := htal + dip

	var ht float64
	switch opt {
	//Airless Altitude
	case "htu":
		ht = htu
	case "htc":
		ht = htc
	case "htl":
		ht = htl
	//Apparent Altitude
	case "htau":
		ht = htau
	case "htac":
		ht = htac
	case "htal":
		ht = htal
	//Observered Altitude
	case "htou":
		ht = htou
	case "htoc":
		ht = htoc
	case "htol":
		ht = htol
	//Refraksi
	case "Rhtc":
		ht = rhtc
	case "Rhtu":
		ht = rhtu
	case "Rhtl":
		ht = rhtl
	//Dip
	case "Dip":
		ht = dip
	default:
		ht = htc
	}

	return ht
}

//Keterangan:

//htu  = Airles topocentric altitude of The Moon's Upper Limb
//htc  = Airless topocentric altitude of The Moon's Center Limb
//htl  = Airles topocentric altitude of The Moon's Lower Limb

//htal = Apparent topocentric altitude of The Moon's Lower Limb
//htac = Apparent topocentric altitude of The Moon's Center Limb
//htau = Apparent topocentric altitude of The Moon's Upper Limb

//htou = Observed altitude of The Moon's Upper Limb
//htoc = Observed altitude of The Moon's Center Limb
//htol = Observed altitude of The Moon's Lower Limb

func (mc *MoonCalculator) MoonSunTopocentricElongation(jd float64, deltaT float64, gLon float64, gLat float64, elev float64) float64 {
	dltaS := mc.Sn.SunTopocentricDeclination(
		jd,
		deltaT,
		gLon,
		gLat,
		elev,
	)
	alphS := mc.Sn.SunTopocentricRightAscension(
		jd,
		deltaT,
		gLon,
		gLat,
		elev,
	)
	dltaM := mc.MoonTopocentricDeclination(
		jd,
		deltaT,
		gLon,
		gLat,
		elev,
	)
	alphM := mc.MoonTopocentricRightAscension(
		jd,
		deltaT,
		gLon,
		gLat,
		elev,
	)

	d := mc.Mf.Deg(
		math.Acos(
			math.Sin(mc.Mf.Rad(dltaS))*math.Sin(mc.Mf.Rad(dltaM)) +
				math.Cos(mc.Mf.Rad(dltaS))*
					math.Cos(mc.Mf.Rad(dltaM))*
					math.Cos(mc.Mf.Rad(alphS-alphM)),
		),
	)

	return d
}

func (mc *MoonCalculator) MoonTopocentricPhaseAngle(jd float64, deltaT float64, gLon float64, gLat float64, elev float64) float64 {
	rSn := mc.Sn.SunGeocentricDistance(jd, "KM")
	rMn := mc.MoonGeocentricDistance(jd, "KM")
	d := mc.MoonSunTopocentricElongation(jd, deltaT, gLon, gLat, elev)

	i := mc.Mf.Deg(math.Atan2(rSn*math.Sin(mc.Mf.Rad(d)), rMn-rSn*math.Cos(mc.Mf.Rad(d))))
	return i
}

func (mc *MoonCalculator) MoonTopocentricDiskIlluminatedFraction(jd float64, deltaT float64, gLon float64, gLat float64, elev float64) float64 {
	rSn := mc.Sn.SunGeocentricDistance(jd, "KM")
	rMn := mc.MoonGeocentricDistance(jd, "KM")
	d := mc.MoonSunTopocentricElongation(jd, deltaT, gLon, gLat, elev)

	i := mc.Mf.Deg(math.Atan2(rSn*math.Sin(mc.Mf.Rad(d)), rMn-rSn*math.Cos(mc.Mf.Rad(d))))
	k := ((1 + math.Cos(mc.Mf.Rad(i))) / 2) * 100
	return k
}

func (mc *MoonCalculator) MoonTopocentricBrightLimbAngle(jd float64, deltaT float64, gLon float64, gLat float64, elev float64) float64 {
	dltaSn := mc.Sn.SunTopocentricDeclination(jd, deltaT, gLon, gLat, elev)
	alphSn := mc.Sn.SunTopocentricRightAscension(
		jd,
		deltaT,
		gLon,
		gLat,
		elev,
	)
	dltaMn := mc.MoonTopocentricDeclination(jd, deltaT, gLon, gLat, elev)
	alphMn := mc.MoonTopocentricRightAscension(jd, deltaT, gLon, gLat, elev)

	x := mc.Mf.Mod(
		mc.Mf.Deg(
			math.Atan2(
				math.Cos(mc.Mf.Rad(dltaSn))*math.Sin(mc.Mf.Rad(alphSn-alphMn)),
				math.Sin(mc.Mf.Rad(dltaSn))*math.Cos(mc.Mf.Rad(dltaMn))-
					math.Cos(mc.Mf.Rad(dltaSn))*
						math.Sin(mc.Mf.Rad(dltaMn))*
						math.Cos(mc.Mf.Rad(alphSn-alphMn)),
			),
		),
		360,
	)
	return x
}

func (mc *MoonCalculator) MoonPhasesModified(hijriMonth int, hijriYear int, moonPhaseKind int) float64 {
	k := float64(hijriMonth + 12*hijriYear - 17050)

	var kII float64
	switch moonPhaseKind {
	case 1:
		kII = 0.0
	case 2:
		kII = 0.25
	case 3:
		kII = 0.5
	case 4:
		kII = 0.75
	default:
		kII = 0.0
	}

	k = mc.Mf.Floor(k) + kII

	t := k / 1236.85
	t2 := t * t
	t3 := t2 * t
	t4 := t3 * t

	jdeMMP :=
		2451550.09766 +
			29.530588861*k +
			0.00015437*t2 -
			0.00000015*t3 +
			0.00000000073*t4

	e := 1 - 0.002516*t - 0.0000074*t2

	m := 2.5534 + 29.1053567*k - 0.0000014*t2 - 0.00000011*t3
	m = mc.Mf.Rad(mc.Mf.Mod(m, 360))

	mp :=
		201.5643 +
			385.81693528*k +
			0.0107582*t2 +
			0.00001238*t3 -
			0.000000058*t4
	mp = mc.Mf.Rad(mc.Mf.Mod(mp, 360))

	f :=
		160.7108 +
			390.67050284*k -
			0.0016118*t2 -
			0.00000227*t3 +
			0.000000011*t4
	f = mc.Mf.Rad(mc.Mf.Mod(f, 360))

	om := 124.7746 - 1.56375588*k + 0.0020672*t2 + 0.00000215*t3
	om = mc.Mf.Rad(mc.Mf.Mod(om, 360))

	a1 := mc.Mf.Rad(mc.Mf.Mod(299.77+0.107408*k-0.009173*t*t, 360))
	a2 := mc.Mf.Rad(mc.Mf.Mod(251.88+0.016321*k, 360))
	a3 := mc.Mf.Rad(mc.Mf.Mod(251.83+26.651886*k, 360))
	a4 := mc.Mf.Rad(mc.Mf.Mod(349.42+36.412478*k, 360))
	a5 := mc.Mf.Rad(mc.Mf.Mod(84.66+18.206239*k, 360))
	a6 := mc.Mf.Rad(mc.Mf.Mod(141.74+53.303771*k, 360))
	a7 := mc.Mf.Rad(mc.Mf.Mod(207.14+2.453732*k, 360))
	a8 := mc.Mf.Rad(mc.Mf.Mod(154.84+7.30686*k, 360))
	a9 := mc.Mf.Rad(mc.Mf.Mod(34.52+27.261239*k, 360))
	a10 := mc.Mf.Rad(mc.Mf.Mod(207.19+0.121824*k, 360))
	a11 := mc.Mf.Rad(mc.Mf.Mod(291.34+1.844379*k, 360))
	a12 := mc.Mf.Rad(mc.Mf.Mod(161.72+24.198154*k, 360))
	a13 := mc.Mf.Rad(mc.Mf.Mod(239.56+25.513099*k, 360))
	a14 := mc.Mf.Rad(mc.Mf.Mod(331.55+3.592518*k, 360))

	var jdeCorr1 float64
	switch moonPhaseKind {
	case 1:
		jdeCorr1 =
			-0.4072*math.Sin(mp) +
				0.17241*e*math.Sin(m) +
				0.01608*math.Sin(2*mp) +
				0.01039*math.Sin(2*f) +
				0.00739*e*math.Sin(mp-m) -
				0.00514*e*math.Sin(mp+m) +
				0.00208*e*e*math.Sin(2*m) -
				0.00111*math.Sin(mp-2*f) -
				0.00057*math.Sin(mp+2*f) +
				0.00056*e*math.Sin(2*mp+m) -
				0.00042*math.Sin(3*mp) +
				0.00042*e*math.Sin(m+2*f) +
				0.00038*e*math.Sin(m-2*f) -
				0.00024*e*math.Sin(2*mp-m) -
				0.00017*math.Sin(om) -
				0.00007*math.Sin(mp+2*m) +
				0.00004*math.Sin(2*mp-2*f) +
				0.00004*math.Sin(3*m) +
				0.00003*math.Sin(mp+m-2*f) +
				0.00003*math.Sin(2*mp+2*f) -
				0.00003*math.Sin(mp+m+2*f) +
				0.00003*math.Sin(mp-m+2*f) -
				0.00002*math.Sin(mp-m-2*f) -
				0.00002*math.Sin(3*mp+m) +
				0.00002*math.Sin(4*mp)

	case 3:
		jdeCorr1 =
			-0.40614*math.Sin(mp) +
				0.17302*e*math.Sin(m) +
				0.01614*math.Sin(2*mp) +
				0.01043*math.Sin(2*f) +
				0.00734*e*math.Sin(mp-m) -
				0.00514*e*math.Sin(mp+m) +
				0.00209*e*e*math.Sin(2*m) -
				0.00111*math.Sin(mp-2*f) -
				0.00057*math.Sin(mp+2*f) +
				0.00056*e*math.Sin(2*mp+m) -
				0.00042*math.Sin(3*mp) +
				0.00042*e*math.Sin(m+2*f) +
				0.00038*e*math.Sin(m-2*f) -
				0.00024*e*math.Sin(2*mp-m) -
				0.00017*math.Sin(om) -
				0.00007*math.Sin(mp+2*m) +
				0.00004*math.Sin(2*mp-2*f) +
				0.00004*math.Sin(3*m) +
				0.00003*math.Sin(mp+m-2*f) +
				0.00003*math.Sin(2*mp+2*f) -
				0.00003*math.Sin(mp+m+2*f) +
				0.00003*math.Sin(mp-m+2*f) -
				0.00002*math.Sin(mp-m-2*f) -
				0.00002*math.Sin(3*mp+m) +
				0.00002*math.Sin(4*mp)

	case 2, 4:
		jdeCorr1 =
			-0.62801*math.Sin(mp) +
				0.17172*e*math.Sin(m) -
				0.01183*e*math.Sin(mp+m) +
				0.00862*math.Sin(2*mp) +
				0.00804*math.Sin(2*f) +
				0.00454*e*math.Sin(mp-m) +
				0.00204*e*e*math.Sin(2*m) -
				0.0018*math.Sin(mp-2*f) -
				0.0007*math.Sin(mp+2*f) -
				0.0004*math.Sin(3*mp) -
				0.00034*e*math.Sin(2*mp-m) +
				0.00032*e*math.Sin(m+2*f) +
				0.00032*e*math.Sin(m-2*f) -
				0.00028*e*e*math.Sin(mp+2*m) +
				0.00027*e*math.Sin(2*mp+m) -
				0.00017*math.Sin(om) -
				0.00005*math.Sin(mp-m-2*f) +
				0.00004*math.Sin(2.0*mp+2*f) -
				0.00004*math.Sin(mp+m+2*f) +
				0.00004*math.Sin(mp-2*m) +
				0.00003*math.Sin(mp+m-2*f) +
				0.00003*math.Sin(3*m) +
				0.00002*math.Sin(2*mp-2*f) +
				0.00002*math.Sin(mp-m+2*f) -
				0.00002*math.Sin(3*mp+m)

	default:
		jdeCorr1 = 0.0
	}

	// Extra correction for Quarter phases
	if moonPhaseKind == 2 || moonPhaseKind == 4 {
		w :=
			0.00306 -
				0.00038*e*math.Cos(m) +
				0.00026*math.Cos(mp) -
				0.00002*math.Cos(mp-m) +
				0.00002*math.Cos(mp+m) +
				0.00002*math.Cos(2*f)
		if moonPhaseKind == 2 {
			jdeCorr1 += w
		} else if moonPhaseKind == 4 {
			jdeCorr1 -= w
		}
	}

	jdeCorr2 :=
		0.000325*math.Sin(a1) +
			0.000165*math.Sin(a2) +
			0.000164*math.Sin(a3) +
			0.000126*math.Sin(a4) +
			0.00011*math.Sin(a5) +
			0.000062*math.Sin(a6) +
			0.00006*math.Sin(a7) +
			0.000056*math.Sin(a8) +
			0.000047*math.Sin(a9) +
			0.000042*math.Sin(a10) +
			0.00004*math.Sin(a11) +
			0.000037*math.Sin(a12) +
			0.000035*math.Sin(a13) +
			0.000023*math.Sin(a14)

	result := jdeMMP + jdeCorr1 + jdeCorr2
	return result
}

func (mc *MoonCalculator) JdeEclipseModified(hijriMonth int, hijriYear int, eclipseKind int) float64 {
	var k float64

	switch eclipseKind {
	case 1:
		k =
			mc.Mf.Floor(
				float64(hijriMonth+12*hijriYear)-17048.5,
			) +
				0.0
	case 2:
		k =
			math.Floor(float64(hijriMonth+12*hijriYear)-17049.5) +
				0.5
	default:
		k =
			math.Floor(float64(hijriMonth+12*hijriYear)-17048.5) +
				0.0
	}

	t := k / 1236.85
	t2 := t * t
	t3 := t2 * t
	t4 := t3 * t

	jdeMMP :=
		2451550.09766 +
			29.530588861*k +
			0.00015437*t2 -
			0.000000150*t3 +
			0.00000000073*t4

	e := 1 - 0.002516*t - 0.0000074*t2

	m := 2.5534 + 29.1053567*k - 0.0000014*t2 - 0.00000011*t3
	m = mc.Mf.Rad(mc.Mf.Mod(m, 360))

	mp :=
		201.5643 +
			385.81693528*k +
			0.0107582*t2 +
			0.00001238*t3 -
			0.000000058*t4
	mp = mc.Mf.Rad(mc.Mf.Mod(mp, 360))

	f :=
		160.7108 +
			390.67050284*k -
			0.0016118*t2 -
			0.00000227*t3 +
			0.000000011*t4
	f = mc.Mf.Rad(mc.Mf.Mod(f, 360))

	omg := 124.7746 - 1.56375588*k + 0.0020672*t2 + 0.00000215*t3
	omg = mc.Mf.Rad(mc.Mf.Mod(omg, 360))

	if mc.Mf.Abs(math.Sin(f)) > 0.36 {
		return 0.0
	} else {
		f1 := mc.Mf.Deg(f) - 0.02665*math.Sin(omg)
		f1 = mc.Mf.Rad(mc.Mf.Mod(f1, 360))

		a1 := 299.77 + 0.107408*k - 0.009173*t2
		a1 = mc.Mf.Rad(mc.Mf.Mod(a1, 360))

		var jdeCorr float64
		switch eclipseKind {
		case 1:
			jdeCorr = -0.4075*math.Sin(mp) + 0.1721*e*math.Sin(m)
		case 2:
			jdeCorr = -0.4065*math.Sin(mp) + 0.1727*e*math.Sin(m)
		default:
			jdeCorr = -0.4075*math.Sin(mp) + 0.1721*e*math.Sin(m)
		}

		jdeCorr =
			jdeCorr +
				0.0161*math.Sin(2*mp) -
				0.0097*math.Sin(2*f1) +
				0.0073*e*math.Sin(mp-m) -
				0.0050*e*math.Sin(mp+m) -
				0.0023*math.Sin(mp-2*f1) +
				0.0021*e*math.Sin(2*m) +
				0.0012*math.Sin(mp+2*f1) +
				0.0006*e*math.Sin(2*mp+m) -
				0.0004*math.Sin(3*mp) -
				0.0003*e*math.Sin(m+2*f1) +
				0.0003*math.Sin(a1) -
				0.0002*e*math.Sin(m-2*f1) -
				0.0002*e*math.Sin(2*mp-m) -
				0.0002*math.Sin(omg)

		return jdeMMP + jdeCorr
	}
}

func (mc *MoonCalculator) MoonPhasesModifiedJD(jd float64, moonPhaseKind int) float64 {
	// Perhitungan nilai k (nomor fase bulan sejak Januari 2000)
	// k = 0 adalah nomor fase bulan baru pada 6 Januari 2000
	k := mc.Mf.Floor((jd - 2451548) / 29.530589)

	var kII float64
	switch moonPhaseKind {
	case 1:
		kII = 0.0
	case 2:
		kII = 0.25
	case 3:
		kII = 0.5
	case 4:
		kII = 0.75
	default:
		kII = 0.0
	}

	k = mc.Mf.Floor(k) + kII

	t := k / 1236.85
	t2 := t * t
	t3 := t2 * t
	t4 := t3 * t

	jdeMMP :=
		2451550.09766 +
			29.530588861*k +
			0.00015437*t2 -
			0.00000015*t3 +
			0.00000000073*t4

	e := 1 - 0.002516*t - 0.0000074*t2

	m := 2.5534 + 29.1053567*k - 0.0000014*t2 - 0.00000011*t3
	m = mc.Mf.Rad(mc.Mf.Mod(m, 360))

	mp :=
		201.5643 +
			385.81693528*k +
			0.0107582*t2 +
			0.00001238*t3 -
			0.000000058*t4
	mp = mc.Mf.Rad(mc.Mf.Mod(mp, 360))

	f :=
		160.7108 +
			390.67050284*k -
			0.0016118*t2 -
			0.00000227*t3 +
			0.000000011*t4
	f = mc.Mf.Rad(mc.Mf.Mod(f, 360))

	om := 124.7746 - 1.56375588*k + 0.0020672*t2 + 0.00000215*t3
	om = mc.Mf.Rad(mc.Mf.Mod(om, 360))

	a1 := mc.Mf.Rad(mc.Mf.Mod(299.77+0.107408*k-0.009173*t*t, 360))
	a2 := mc.Mf.Rad(mc.Mf.Mod(251.88+0.016321*k, 360))
	a3 := mc.Mf.Rad(mc.Mf.Mod(251.83+26.651886*k, 360))
	a4 := mc.Mf.Rad(mc.Mf.Mod(349.42+36.412478*k, 360))
	a5 := mc.Mf.Rad(mc.Mf.Mod(84.66+18.206239*k, 360))
	a6 := mc.Mf.Rad(mc.Mf.Mod(141.74+53.303771*k, 360))
	a7 := mc.Mf.Rad(mc.Mf.Mod(207.14+2.453732*k, 360))
	a8 := mc.Mf.Rad(mc.Mf.Mod(154.84+7.30686*k, 360))
	a9 := mc.Mf.Rad(mc.Mf.Mod(34.52+27.261239*k, 360))
	a10 := mc.Mf.Rad(mc.Mf.Mod(207.19+0.121824*k, 360))
	a11 := mc.Mf.Rad(mc.Mf.Mod(291.34+1.844379*k, 360))
	a12 := mc.Mf.Rad(mc.Mf.Mod(161.72+24.198154*k, 360))
	a13 := mc.Mf.Rad(mc.Mf.Mod(239.56+25.513099*k, 360))
	a14 := mc.Mf.Rad(mc.Mf.Mod(331.55+3.592518*k, 360))

	var jdeCorr1 float64
	switch moonPhaseKind {
	case 1:
		jdeCorr1 =
			-0.4072*math.Sin(mp) +
				0.17241*e*math.Sin(m) +
				0.01608*math.Sin(2*mp) +
				0.01039*math.Sin(2*f) +
				0.00739*e*math.Sin(mp-m) -
				0.00514*e*math.Sin(mp+m) +
				0.00208*e*e*math.Sin(2*m) -
				0.00111*math.Sin(mp-2*f) -
				0.00057*math.Sin(mp+2*f) +
				0.00056*e*math.Sin(2*mp+m) -
				0.00042*math.Sin(3*mp) +
				0.00042*e*math.Sin(m+2*f) +
				0.00038*e*math.Sin(m-2*f) -
				0.00024*e*math.Sin(2*mp-m) -
				0.00017*math.Sin(om) -
				0.00007*math.Sin(mp+2*m) +
				0.00004*math.Sin(2*mp-2*f) +
				0.00004*math.Sin(3*m) +
				0.00003*math.Sin(mp+m-2*f) +
				0.00003*math.Sin(2*mp+2*f) -
				0.00003*math.Sin(mp+m+2*f) +
				0.00003*math.Sin(mp-m+2*f) -
				0.00002*math.Sin(mp-m-2*f) -
				0.00002*math.Sin(3*mp+m) +
				0.00002*math.Sin(4*mp)

	case 3:
		jdeCorr1 =
			-0.40614*math.Sin(mp) +
				0.17302*e*math.Sin(m) +
				0.01614*math.Sin(2*mp) +
				0.01043*math.Sin(2*f) +
				0.00734*e*math.Sin(mp-m) -
				0.00514*e*math.Sin(mp+m) +
				0.00209*e*e*math.Sin(2*m) -
				0.00111*math.Sin(mp-2*f) -
				0.00057*math.Sin(mp+2*f) +
				0.00056*e*math.Sin(2*mp+m) -
				0.00042*math.Sin(3*mp) +
				0.00042*e*math.Sin(m+2*f) +
				0.00038*e*math.Sin(m-2*f) -
				0.00024*e*math.Sin(2*mp-m) -
				0.00017*math.Sin(om) -
				0.00007*math.Sin(mp+2*m) +
				0.00004*math.Sin(2*mp-2*f) +
				0.00004*math.Sin(3*m) +
				0.00003*math.Sin(mp+m-2*f) +
				0.00003*math.Sin(2*mp+2*f) -
				0.00003*math.Sin(mp+m+2*f) +
				0.00003*math.Sin(mp-m+2*f) -
				0.00002*math.Sin(mp-m-2*f) -
				0.00002*math.Sin(3*mp+m) +
				0.00002*math.Sin(4*mp)

	case 2, 4:
		jdeCorr1 =
			-0.62801*math.Sin(mp) +
				0.17172*e*math.Sin(m) -
				0.01183*e*math.Sin(mp+m) +
				0.00862*math.Sin(2*mp) +
				0.00804*math.Sin(2*f) +
				0.00454*e*math.Sin(mp-m) +
				0.00204*e*e*math.Sin(2*m) -
				0.0018*math.Sin(mp-2*f) -
				0.0007*math.Sin(mp+2*f) -
				0.0004*math.Sin(3*mp) -
				0.00034*e*math.Sin(2*mp-m) +
				0.00032*e*math.Sin(m+2*f) +
				0.00032*e*math.Sin(m-2*f) -
				0.00028*e*e*math.Sin(mp+2*m) +
				0.00027*e*math.Sin(2*mp+m) -
				0.00017*math.Sin(om) -
				0.00005*math.Sin(mp-m-2*f) +
				0.00004*math.Sin(2.0*mp+2*f) -
				0.00004*math.Sin(mp+m+2*f) +
				0.00004*math.Sin(mp-2*m) +
				0.00003*math.Sin(mp+m-2*f) +
				0.00003*math.Sin(3*m) +
				0.00002*math.Sin(2*mp-2*f) +
				0.00002*math.Sin(mp-m+2*f) -
				0.00002*math.Sin(3*mp+m)

	default:
		jdeCorr1 = 0.0
	}

	// Koreksi tambahan untuk Kuartal (First/Last Quarter)
	if moonPhaseKind == 2 || moonPhaseKind == 4 {
		w :=
			0.00306 -
				0.00038*e*math.Cos(m) +
				0.00026*math.Cos(mp) -
				0.00002*math.Cos(mp-m) +
				0.00002*math.Cos(mp+m) +
				0.00002*math.Cos(2*f)
		if moonPhaseKind == 2 {
			jdeCorr1 += w
		} else if moonPhaseKind == 4 {
			jdeCorr1 -= w
		}
	}

	jdeCorr2 :=
		0.000325*math.Sin(a1) +
			0.000165*math.Sin(a2) +
			0.000164*math.Sin(a3) +
			0.000126*math.Sin(a4) +
			0.00011*math.Sin(a5) +
			0.000062*math.Sin(a6) +
			0.00006*math.Sin(a7) +
			0.000056*math.Sin(a8) +
			0.000047*math.Sin(a9) +
			0.000042*math.Sin(a10) +
			0.00004*math.Sin(a11) +
			0.000037*math.Sin(a12) +
			0.000035*math.Sin(a13) +
			0.000023*math.Sin(a14)

	result := jdeMMP + jdeCorr1 + jdeCorr2
	return result
}

// CATATAN: interpolasi 3 titik atas selisih bujur Matahari−Bulan tidak menangani loncatan 0°/360°
// (bila salah satu bujur melewati 0° di sekitar ijtimak hasilnya bisa meleset) — perilaku Dart dipertahankan.
func (mc *MoonCalculator) GeocentricConjunction(hijriMonth int, hijriYear int, deltaT float64, optR string) float64 {
	jdNMGeo := 0.0
	jdNM := mc.MoonPhasesModified(hijriMonth, hijriYear, 1)

	x1 := jdNM - 1.0/24
	x2 := jdNM
	x3 := jdNM + 1.0/24

	y1 :=
		mc.Sn.SunGeocentricLongitude(x1, deltaT, "Appa") -
			mc.MoonGeocentricLongitude(x1, deltaT, "Appa")
	y2 :=
		mc.Sn.SunGeocentricLongitude(x2, deltaT, "Appa") -
			mc.MoonGeocentricLongitude(x2, deltaT, "Appa")
	y3 :=
		mc.Sn.SunGeocentricLongitude(x3, deltaT, "Appa") -
			mc.MoonGeocentricLongitude(x3, deltaT, "Appa")

	a := y2 - y1
	b := y3 - y2
	c := b - a

	n0 := 0.0

	for i := 1; i <= 2; i++ {
		n0 = -2 * y2 / (a + b + c*n0)
		jdNMGeo = jdNM + n0/24
	}

	lonG := mc.Sn.SunGeocentricLongitude(jdNMGeo, deltaT, "Appa")

	switch optR {
	case "Ijtima":
		return jdNMGeo
	case "Bujur":
		return lonG
	default:
		return jdNMGeo
	}
}

func (mc *MoonCalculator) TopocentricConjunction(hijriMonth int, hijriYear int, deltaT float64, gLon float64, gLat float64, elev float64, optR string) float64 {
	jdNMTopo := 0.0
	jdNM := mc.MoonPhasesModified(hijriMonth, hijriYear, 1)

	x1 := jdNM - 1.0/24
	x2 := jdNM
	x3 := jdNM + 1.0/24

	y1 :=
		mc.Sn.SunTopocentricLongitude(x1, deltaT, gLon, gLat, elev) -
			mc.MoonTopocentricLongitude(x1, deltaT, gLon, gLat, elev)
	y2 :=
		mc.Sn.SunTopocentricLongitude(x2, deltaT, gLon, gLat, elev) -
			mc.MoonTopocentricLongitude(x2, deltaT, gLon, gLat, elev)
	y3 :=
		mc.Sn.SunTopocentricLongitude(x3, deltaT, gLon, gLat, elev) -
			mc.MoonTopocentricLongitude(x3, deltaT, gLon, gLat, elev)

	a := y2 - y1
	b := y3 - y2
	c := b - a

	n0 := 0.0
	n0 = -2 * y2 / (a + b + c*n0)

	for i := 1; i <= 3; i++ {
		n0 = -2 * y2 / (a + b + c*n0)
		jdNMTopo = jdNM + n0/24
	}

	lonT := mc.Sn.SunTopocentricLongitude(
		jdNMTopo,
		deltaT,
		gLon,
		gLat,
		elev,
	)

	switch optR {
	case "Ijtima":
		return jdNMTopo
	case "Bujur":
		return lonT
	default:
		return jdNMTopo
	}
}

func (mc *MoonCalculator) MoonTransitRiseSet(tglM int, blnM int, thnM int, gLon float64, gLat float64, elev float64, tmZn float64, trsType string, maxItr int) float64 {
	var jd00LT float64
	var jd00UT float64
	var jde00UT float64
	alphaMm1d := 0.0
	alphaM00d := 0.0
	alphaMp1d := 0.0
	deltaMm1d := 0.0
	deltaM00d := 0.0
	deltaMp1d := 0.0
	var pi float64
	h0 := 0.0
	var cosHA0 float64
	var ha0 float64
	var t float64
	theta0 := 0.0
	m := 0.0
	sTheta0 := 0.0
	nT := 0.0
	alphaM := 0.0
	deltaM := 0.0
	ha := 0.0
	h := 0.0
	dltm := 0.0
	var jdTRS float64
	ttrs := 0.0

	// CATATAN: `tmZn` dipakai sebagai jam lokal sekaligus zona waktu (→ 0h UT), lalu mundur 1 hari.
	jd00UT = mc.Jd.Kmjd(float64(tglM), float64(blnM), float64(thnM), tmZn, tmZn) + -1

	for dItr := 1; dItr <= 3; dItr++ {
		jde00UT = jd00UT + mc.Dt.DeltaT(jd00UT)/86400.0
		alphaMm1d = mc.MoonGeocentricRightAscension(jde00UT-1, 0)
		alphaM00d = mc.MoonGeocentricRightAscension(jde00UT-0, 0)
		alphaMp1d = mc.MoonGeocentricRightAscension(jde00UT+1, 0)

		if trsType == "TRANSIT" {
			deltaM00d = 0
			deltaMm1d = 0
			deltaMp1d = 0
		} else {
			deltaMm1d = mc.MoonGeocentricDeclination(jde00UT-1, 0)
			deltaM00d = mc.MoonGeocentricDeclination(jde00UT-0, 0)
			deltaMp1d = mc.MoonGeocentricDeclination(jde00UT+1, 0)
		}

		pi = mc.MoonEquatorialHorizontalParallax(jde00UT, 0)

		h0 = -(34.0 / 60) + 0.7275*pi //- 0.0353 * math.Sqrt(elev);
		cosHA0 =
			(math.Sin(mc.Mf.Rad(h0)) - math.Sin(mc.Mf.Rad(gLat))*math.Sin(mc.Mf.Rad(deltaM00d))) /
				(math.Cos(mc.Mf.Rad(gLat)) * math.Cos(mc.Mf.Rad(deltaM00d)))

		if math.Abs(cosHA0) <= 1 {
			ha0 = mc.Mf.Deg(math.Acos(cosHA0))
		} else {
			// CATATAN: |cosHA0| > 1 (Bulan tak terbit/terbenam) → ha0 = 0, RISE/SET jadi setara TRANSIT.
			ha0 = 0
		}

		t = (jde00UT - 2451545) / 36525

		theta0 =
			(100.46061837) +
				(36000.770053608 * t) +
				(0.000387933 * t * t) -
				(math.Pow(t, 3.0) / 38710000) +
				(mc.Nt.NutationInLongitude(jde00UT) *
					math.Cos(mc.Mf.Rad(mc.Nt.ObliquityOfEcliptic(jde00UT))))

		theta0 = mc.Mf.Mod(theta0, 360)

		m = (alphaM00d - gLon - theta0) / 360

		switch trsType {
		case "TRANSIT":
			// m = m (tidak berubah)
		case "RISE":
			m = m - ha0/360
		case "SET":
			m = m + ha0/360
		default:
		}

		m = mc.Mf.Mod(m, 1)

		for itr := 1; itr <= maxItr; itr++ {
			sTheta0 = theta0 + 360.985647*m
			sTheta0 = mc.Mf.Mod(sTheta0, 360)
			nT = m
			alphaM = mc.Mf.Mod(
				alphaM00d+
					nT/
						2.0*
						(mc.Mf.Mod((alphaM00d-alphaMm1d), 360)+
							mc.Mf.Mod((alphaMp1d-alphaM00d), 360)+
							nT*
								(mc.Mf.Mod((alphaMp1d-alphaM00d), 360)-
									mc.Mf.Mod((alphaM00d-alphaMm1d), 360))),
				360,
			)

			if trsType == "TRANSIT" {
				deltaM = 0
			} else {
				deltaM =
					deltaM00d +
						nT/
							2.0*
							((deltaM00d-deltaMm1d)+
								(deltaMp1d-deltaM00d)+
								nT*((deltaMp1d-deltaM00d)-(deltaM00d-deltaMm1d)))
			}

			ha = sTheta0 + gLon - alphaM

			if mc.Mf.Mod(ha, 360) > 180 {
				ha = mc.Mf.Mod(ha, 360) - 360
			} else {
				ha = mc.Mf.Mod(ha, 360)
			}

			h = mc.Mf.Deg(
				math.Asin(
					math.Sin(mc.Mf.Rad(gLat))*math.Sin(mc.Mf.Rad(deltaM)) +
						math.Cos(mc.Mf.Rad(gLat))*math.Cos(mc.Mf.Rad(deltaM))*math.Cos(mc.Mf.Rad(ha)),
				),
			)

			switch trsType {
			case "TRANSIT":
				dltm = -ha / 360
			case "RISE", "SET":
				dltm =
					(h - h0) /
						(360 *
							math.Cos(mc.Mf.Rad(deltaM)) *
							math.Cos(mc.Mf.Rad(gLat)) *
							math.Sin(mc.Mf.Rad(ha)))
			default:
			}

			m = mc.Mf.Mod(m+dltm, 1)
		}

		jdTRS = jd00UT + m
		jd00LT = mc.Jd.Kmjd(float64(tglM), float64(blnM), float64(thnM), 0, tmZn)
		ttrs = parseFloat(mc.Jd.Jdkm(jdTRS, tmZn, "JAMDES"))

		if (jdTRS >= (jd00LT + 0)) && (jdTRS <= (jd00LT + 1)) {
			ttrs = parseFloat(mc.Jd.Jdkm(jdTRS, tmZn, "JAMDES"))
		} else {
			jd00UT = jd00UT + 1
			// CATATAN: 0 juga berarti "tidak ditemukan", ambigu dengan pukul 00:00.
			ttrs = 0
		}
	}
	return ttrs
}
