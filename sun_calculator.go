package persistimes

import (
	"math"
	"strings"
)

// SunCalculator: port SunCalculator (persis_times/lib/src/core/astronomy/sun_function_meeus.dart):
// posisi Matahari VSOP87 tereduksi (Meeus bab 25 & 32). Nilai nol langsung bisa dipakai.
//
// Menyimpan cache L/B/R per jd (seperti Dart/Java) sehingga method memakai receiver pointer dan nilai
// SunCalculator tidak aman dipakai bersamaan dari beberapa goroutine.
type SunCalculator struct {
	Mf        MathFunction
	Nt        NutationCalculator
	Dt        DynamicalTime
	JulianDay JulianDay

	cacheJdL *float64
	cacheL   *float64

	cacheJdB *float64
	cacheB   *float64

	cacheJdR *float64
	cacheR   *float64
}

// ═══════════════════════════════════════════════════════════════
// ── CACHE ─────────────────────────────────────────────────────
// earthHeliocentricLongitude, earthHeliocentricLatitude, dan
// earthRadiusVector hanya bergantung pada `jd` (TIDAK ada deltaT
// di versi Meeus ini — tau = (jd - 2451545)/365250 langsung dari
// jd). Method2 lain (sunGeocentricLongitude, Latitude,
// RightAscension, Declination, GreenwichHourAngle, equationOfTime,
// Distance, Semidiameter, Parallax, dst) semuanya memanggil 1 atau
// lebih dari 3 method ini dengan `jd` yang sama dalam satu iterasi
// -> cache berbasis `jd` sudah cukup.
// ═══════════════════════════════════════════════════════════════

// EarthHeliocentricLongitude — DENGAN CACHE.
func (sc *SunCalculator) EarthHeliocentricLongitude(jd float64) float64 {
	// ✅ Cek cache dulu
	if sc.cacheJdL != nil && *sc.cacheJdL == jd && sc.cacheL != nil {
		return *sc.cacheL
	}

	tau := (jd - 2451545.0) / 365250.0

	// L0
	l0 := 0.0
	l0 += 175347046 * math.Cos(0+0*tau)
	l0 += 3341656 * math.Cos(4.6692568+6283.07585*tau)
	l0 += 34894 * math.Cos(4.6261+12566.1517*tau)
	l0 += 3497 * math.Cos(2.7441+5753.3849*tau)
	l0 += 3418 * math.Cos(2.8289+3.5231*tau)
	l0 += 3136 * math.Cos(3.6277+77713.7715*tau)
	l0 += 2676 * math.Cos(4.4181+7860.4194*tau)
	l0 += 2343 * math.Cos(6.1352+3930.2097*tau)
	l0 += 1324 * math.Cos(0.7425+11506.7698*tau)
	l0 += 1273 * math.Cos(2.0371+529.691*tau)
	l0 += 1199 * math.Cos(1.1096+1577.3435*tau)
	l0 += 990 * math.Cos(5.233+5884.927*tau)
	l0 += 902 * math.Cos(2.045+26.298*tau)
	l0 += 857 * math.Cos(3.508+398.149*tau)
	l0 += 780 * math.Cos(1.179+5223.694*tau)
	l0 += 753 * math.Cos(2.533+5507.553*tau)
	l0 += 505 * math.Cos(4.583+18849.228*tau)
	l0 += 492 * math.Cos(4.205+775.523*tau)
	l0 += 357 * math.Cos(2.92+0.067*tau)
	l0 += 317 * math.Cos(5.849+11790.629*tau)
	l0 += 284 * math.Cos(1.899+796.298*tau)
	l0 += 271 * math.Cos(0.315+10977.079*tau)
	l0 += 243 * math.Cos(0.345+5486.778*tau)
	l0 += 206 * math.Cos(4.806+2544.314*tau)
	l0 += 205 * math.Cos(1.869+5573.143*tau)
	l0 += 202 * math.Cos(2.458+6069.777*tau)
	l0 += 156 * math.Cos(0.833+213.299*tau)
	l0 += 132 * math.Cos(3.411+2942.463*tau)
	l0 += 126 * math.Cos(1.083+20.775*tau)
	l0 += 115 * math.Cos(0.645+0.98*tau)
	l0 += 103 * math.Cos(0.636+4694.003*tau)
	l0 += 102 * math.Cos(0.976+15720.839*tau)
	l0 += 102 * math.Cos(4.267+7.114*tau)
	l0 += 99 * math.Cos(6.21+2146.17*tau)
	l0 += 98 * math.Cos(0.68+155.42*tau)
	l0 += 86 * math.Cos(5.98+161000.69*tau)
	l0 += 85 * math.Cos(1.3+6275.96*tau)
	l0 += 85 * math.Cos(3.67+71430.7*tau)
	l0 += 80 * math.Cos(1.81+17260.15*tau)
	l0 += 79 * math.Cos(3.04+12036.46*tau)
	l0 += 75 * math.Cos(1.76+5088.63*tau)
	l0 += 74 * math.Cos(3.5+3154.69*tau)
	l0 += 74 * math.Cos(4.68+801.82*tau)
	l0 += 70 * math.Cos(0.83+9437.76*tau)
	l0 += 62 * math.Cos(3.98+8827.39*tau)
	l0 += 61 * math.Cos(1.82+7084.9*tau)
	l0 += 57 * math.Cos(2.78+6286.6*tau)
	l0 += 56 * math.Cos(4.39+14143.5*tau)
	l0 += 56 * math.Cos(3.47+6279.55*tau)
	l0 += 52 * math.Cos(0.19+12139.55*tau)
	l0 += 52 * math.Cos(1.33+1748.02*tau)
	l0 += 51 * math.Cos(0.28+5856.48*tau)
	l0 += 49 * math.Cos(0.49+1194.45*tau)
	l0 += 41 * math.Cos(5.37+8429.24*tau)
	l0 += 41 * math.Cos(2.4+19651.05*tau)
	l0 += 39 * math.Cos(6.17+10447.39*tau)
	l0 += 37 * math.Cos(6.04+10213.29*tau)
	l0 += 37 * math.Cos(2.57+1059.38*tau)
	l0 += 36 * math.Cos(1.71+2352.87*tau)
	l0 += 36 * math.Cos(1.78+6812.77*tau)
	l0 += 33 * math.Cos(0.59+17789.85*tau)
	l0 += 30 * math.Cos(0.44+83996.85*tau)
	l0 += 30 * math.Cos(2.74+1349.87*tau)
	l0 += 25 * math.Cos(3.16+4690.48*tau)

	// L1
	l1 := 0.0
	l1 += 628331966747.0 * math.Cos(0+0*tau)
	l1 += 206059 * math.Cos(2.678235+6283.07585*tau)
	l1 += 4303 * math.Cos(2.6351+12566.1517*tau)
	l1 += 425 * math.Cos(1.59+3.523*tau)
	l1 += 119 * math.Cos(5.796+26.298*tau)
	l1 += 109 * math.Cos(2.966+1577.344*tau)
	l1 += 93 * math.Cos(2.59+18849.23*tau)
	l1 += 72 * math.Cos(1.14+529.69*tau)
	l1 += 68 * math.Cos(1.87+398.15*tau)
	l1 += 67 * math.Cos(4.41+5507.55*tau)
	l1 += 59 * math.Cos(2.89+5223.69*tau)
	l1 += 56 * math.Cos(2.17+155.42*tau)
	l1 += 45 * math.Cos(0.4+796.3*tau)
	l1 += 36 * math.Cos(0.47+775.52*tau)
	l1 += 29 * math.Cos(2.65+7.11*tau)
	l1 += 21 * math.Cos(5.34+0.98*tau)
	l1 += 19 * math.Cos(1.85+5486.78*tau)
	l1 += 19 * math.Cos(4.97+213.3*tau)
	l1 += 17 * math.Cos(2.99+6275.96*tau)
	l1 += 16 * math.Cos(0.03+2544.31*tau)
	l1 += 16 * math.Cos(1.43+2146.17*tau)
	l1 += 15 * math.Cos(1.21+10977.08*tau)
	l1 += 12 * math.Cos(2.83+1748.02*tau)
	l1 += 12 * math.Cos(3.26+5088.63*tau)
	l1 += 12 * math.Cos(5.27+1194.45*tau)
	l1 += 12 * math.Cos(2.08+4694.0*tau)
	l1 += 11 * math.Cos(0.77+553.57*tau)
	l1 += 10 * math.Cos(1.3+6286.6*tau)
	l1 += 10 * math.Cos(4.24+1349.87*tau)
	l1 += 9 * math.Cos(2.7+242.73*tau)
	l1 += 9 * math.Cos(5.64+951.72*tau)
	l1 += 8 * math.Cos(5.3+2352.87*tau)
	l1 += 6 * math.Cos(2.65+9437.76*tau)
	l1 += 6 * math.Cos(4.67+4690.48*tau)

	// L2
	l2 := 0.0
	l2 += 52919 * math.Cos(0+0*tau)
	l2 += 8720 * math.Cos(1.0721+6283.0758*tau)
	l2 += 309 * math.Cos(0.867+12566.152*tau)
	l2 += 27 * math.Cos(0.05+3.52*tau)
	l2 += 16 * math.Cos(5.19+26.3*tau)
	l2 += 16 * math.Cos(3.68+155.42*tau)
	l2 += 10 * math.Cos(0.76+18849.23*tau)
	l2 += 9 * math.Cos(2.06+77713.77*tau)
	l2 += 7 * math.Cos(0.83+775.52*tau)
	l2 += 5 * math.Cos(4.66+1577.34*tau)
	l2 += 4 * math.Cos(1.03+7.11*tau)
	l2 += 4 * math.Cos(3.44+5573.14*tau)
	l2 += 3 * math.Cos(5.14+796.3*tau)
	l2 += 3 * math.Cos(6.05+5507.55*tau)
	l2 += 3 * math.Cos(1.19+242.73*tau)
	l2 += 3 * math.Cos(6.12+529.69*tau)
	l2 += 3 * math.Cos(0.31+398.15*tau)
	l2 += 3 * math.Cos(2.28+553.57*tau)
	l2 += 2 * math.Cos(4.38+5223.69*tau)
	l2 += 2 * math.Cos(3.75+0.98*tau)

	// L3
	l3 := 0.0
	l3 += 289 * math.Cos(5.844+6283.076*tau)
	l3 += 35 * math.Cos(0+0*tau)
	l3 += 17 * math.Cos(5.49+12566.15*tau)
	l3 += 3 * math.Cos(5.2+155.42*tau)
	l3 += 1 * math.Cos(4.72+3.52*tau)
	l3 += 1 * math.Cos(5.3+18849.23*tau)
	l3 += 1 * math.Cos(5.97+242.73*tau)

	// L4
	l4 := 0.0
	l4 += 114 * math.Cos(3.142+0*tau)
	l4 += 8 * math.Cos(4.13+6283.08*tau)
	l4 += 1 * math.Cos(3.84+12566.15*tau)

	// L5
	l5 := 0.0
	l5 += 1 * math.Cos(3.14+0*tau)

	l :=
		(l0 +
			l1*tau +
			l2*math.Pow(tau, 2) +
			l3*math.Pow(tau, 3) +
			l4*math.Pow(tau, 4) +
			l5*math.Pow(tau, 5)) /
			100000000.0
	l = sc.Mf.Deg(l)
	l = sc.Mf.Mod(l, 360.0)

	// ✅ Simpan ke cache sebelum return
	sc.cacheJdL = Ptr(jd)
	sc.cacheL = Ptr(l)
	return l
}

// EarthHeliocentricLatitude — DENGAN CACHE.
func (sc *SunCalculator) EarthHeliocentricLatitude(jd float64) float64 {
	// ✅ Cek cache dulu
	if sc.cacheJdB != nil && *sc.cacheJdB == jd && sc.cacheB != nil {
		return *sc.cacheB
	}

	tau := (jd - 2451545.0) / 365250.0

	// B0
	b0 := 0.0
	b0 += 280 * math.Cos(3.199+84334.662*tau)
	b0 += 102 * math.Cos(5.422+5507.553*tau)
	b0 += 80 * math.Cos(3.88+5223.69*tau)
	b0 += 44 * math.Cos(3.7+2352.87*tau)
	b0 += 32 * math.Cos(4.0+1577.34*tau)

	// B1
	b1 := 0.0
	b1 += 9 * math.Cos(3.9+5507.55*tau)
	b1 += 6 * math.Cos(1.73+5223.69*tau)

	b := (b0 + b1*tau) / 100000000.0
	b = sc.Mf.Deg(b)

	// ✅ Simpan ke cache sebelum return
	sc.cacheJdB = Ptr(jd)
	sc.cacheB = Ptr(b)
	return b
}

// EarthRadiusVector — DENGAN CACHE.
func (sc *SunCalculator) EarthRadiusVector(jd float64) float64 {
	// ✅ Cek cache dulu
	if sc.cacheJdR != nil && *sc.cacheJdR == jd && sc.cacheR != nil {
		return *sc.cacheR
	}

	tau := (jd - 2451545.0) / 365250.0

	// R0
	r0 := 0.0
	r0 += 100013989 * math.Cos(0+0*tau)
	r0 += 1670700 * math.Cos(3.0984635+6283.07585*tau)
	r0 += 13956 * math.Cos(3.05525+12566.1517*tau)
	r0 += 3084 * math.Cos(5.1985+77713.7715*tau)
	r0 += 1628 * math.Cos(1.1739+5753.3849*tau)
	r0 += 1576 * math.Cos(2.8469+7860.4194*tau)
	r0 += 925 * math.Cos(5.453+11506.77*tau)
	r0 += 542 * math.Cos(4.564+3930.21*tau)
	r0 += 472 * math.Cos(3.661+5884.927*tau)
	r0 += 346 * math.Cos(0.964+5507.553*tau)
	r0 += 329 * math.Cos(5.9+5223.694*tau)
	r0 += 307 * math.Cos(0.299+5573.143*tau)
	r0 += 243 * math.Cos(4.273+11790.629*tau)
	r0 += 212 * math.Cos(5.847+1577.344*tau)
	r0 += 186 * math.Cos(5.022+10977.079*tau)
	r0 += 175 * math.Cos(3.012+18849.228*tau)
	r0 += 110 * math.Cos(5.055+5486.778*tau)
	r0 += 98 * math.Cos(0.89+6069.78*tau)
	r0 += 86 * math.Cos(5.69+15720.84*tau)
	r0 += 86 * math.Cos(1.27+161000.69*tau)
	r0 += 65 * math.Cos(0.27+17260.15*tau)
	r0 += 63 * math.Cos(0.92+529.69*tau)
	r0 += 57 * math.Cos(2.01+83996.85*tau)
	r0 += 56 * math.Cos(5.24+71430.7*tau)
	r0 += 49 * math.Cos(3.25+2544.31*tau)
	r0 += 47 * math.Cos(2.58+775.52*tau)
	r0 += 45 * math.Cos(5.54+9437.76*tau)
	r0 += 43 * math.Cos(6.01+6275.96*tau)
	r0 += 39 * math.Cos(5.36+4694.0*tau)
	r0 += 38 * math.Cos(2.39+8827.39*tau)
	r0 += 37 * math.Cos(0.83+19651.05*tau)
	r0 += 37 * math.Cos(4.9+12139.55*tau)
	r0 += 36 * math.Cos(1.67+12036.46*tau)
	r0 += 35 * math.Cos(1.84+2942.46*tau)
	r0 += 33 * math.Cos(0.24+7084.9*tau)
	r0 += 32 * math.Cos(0.18+5088.63*tau)
	r0 += 32 * math.Cos(1.78+398.15*tau)
	r0 += 28 * math.Cos(1.21+6286.6*tau)
	r0 += 28 * math.Cos(1.9+6279.55*tau)
	r0 += 26 * math.Cos(4.59+10447.39*tau)

	// R1
	r1 := 0.0
	r1 += 103019 * math.Cos(1.10749+6283.07585*tau)
	r1 += 1721 * math.Cos(1.0644+12566.1517*tau)
	r1 += 702 * math.Cos(3.142+0*tau)
	r1 += 32 * math.Cos(1.02+18849.23*tau)
	r1 += 31 * math.Cos(2.84+5507.55*tau)
	r1 += 25 * math.Cos(1.32+5223.69*tau)
	r1 += 18 * math.Cos(1.42+1577.34*tau)
	r1 += 10 * math.Cos(5.91+10977.08*tau)
	r1 += 9 * math.Cos(1.42+6275.96*tau)
	r1 += 9 * math.Cos(0.27+5486.78*tau)

	// R2
	r2 := 0.0
	r2 += 4359 * math.Cos(5.7846+6283.0758*tau)
	r2 += 124 * math.Cos(5.579+12566.152*tau)
	r2 += 12 * math.Cos(3.14+0*tau)
	r2 += 9 * math.Cos(3.63+77713.77*tau)
	r2 += 6 * math.Cos(1.87+5573.14*tau)
	r2 += 3 * math.Cos(5.47+18849.23*tau)

	// R3
	r3 := 0.0
	r3 += 145 * math.Cos(4.273+6283.076*tau)
	r3 += 7 * math.Cos(3.92+12566.15*tau)

	// R4
	r4 := 0.0
	r4 += 4 * math.Cos(2.56+6283.08*tau)

	r :=
		(r0 +
			r1*tau +
			r2*math.Pow(tau, 2) +
			r3*math.Pow(tau, 3) +
			r4*math.Pow(tau, 4)) /
			100000000.0

	// ✅ Simpan ke cache sebelum return
	sc.cacheJdR = Ptr(jd)
	sc.cacheR = Ptr(r)
	return r
}

// SunGeocentricLongitude.
// CATATAN: parameter `deltaT` di method Meeus ini tidak dipakai (tau/T langsung dari `jd`), sama seperti Dart.
func (sc *SunCalculator) SunGeocentricLongitude(jd float64, deltaT float64, optional string) float64 {
	l := sc.EarthHeliocentricLongitude(jd)
	b := sc.EarthHeliocentricLatitude(jd)
	theta := l + 180.0
	theta = sc.Mf.Mod(theta, 360.0)
	beta := -b

	// To True (Geometric) Geocentric Longitude with FK5 System
	t := (jd - 2451545.0) / 36525.0
	lambdaPrime := theta - 1.397*t - 0.00031*math.Pow(t, 2)
	deltaTheta :=
		(-0.09033 +
			0.03916*
				(math.Cos(sc.Mf.Rad(lambdaPrime))+math.Sin(sc.Mf.Rad(lambdaPrime)))*
				math.Tan(sc.Mf.Rad(beta))) /
			3600.0
	thetaFK5 := theta + deltaTheta

	// To Apparent Geocentric Longitude
	deltaPsi := sc.Nt.NutationInLongitude(jd)
	aberration := (-20.489 / sc.EarthRadiusVector(jd)) / 3600.0
	lambda := thetaFK5 + deltaPsi + aberration
	lambda = sc.Mf.Mod(lambda, 360.0)

	switch optional {
	case "True":
		return thetaFK5
	case "Appa":
		return lambda
	default:
		return lambda
	}
}

// SunGeocentricLatitude.
func (sc *SunCalculator) SunGeocentricLatitude(jd float64, deltaT float64, optional string) float64 {
	l := sc.EarthHeliocentricLongitude(jd)
	b := sc.EarthHeliocentricLatitude(jd)
	theta := l + 180.0
	theta = sc.Mf.Mod(theta, 360.0)
	beta := -b

	// To True (Geometric) Geocentric Latitude with FK5 System
	t := (jd - 2451545.0) / 36525.0
	lambdaPrime := theta - 1.397*t - 0.00031*math.Pow(t, 2)
	deltaBeta :=
		(0.03916 * (math.Cos(sc.Mf.Rad(lambdaPrime)) - math.Sin(sc.Mf.Rad(lambdaPrime)))) /
			3600.0
	betaFK5 := beta + deltaBeta

	switch optional {
	case "True":
		return betaFK5
	case "Appa":
		return betaFK5
	default:
		return betaFK5
	}
}

// SunGeocentricDistance: jarak geosentrik Matahari.
// optResult: "AU" (bawaan), "KM", atau "ER" (spasi diabaikan, huruf bebas).
// Default Dart: optResult "" (= AU; parameter bernama `{String optResult}`).
func (sc *SunCalculator) SunGeocentricDistance(jd float64, optResult string) float64 {
	r := sc.EarthRadiusVector(jd)
	var result float64

	cleanOpt := strings.ToUpper(strings.ReplaceAll(optResult, " ", ""))
	switch cleanOpt {
	case "AU":
		result = r
	case "KM":
		result = r * 149597870.7
	case "ER":
		result = r * 149597870.7 / 6371.0
	default:
		result = r
	}

	return result
}

func (sc *SunCalculator) SunGeocentricRightAscension(jd float64, deltaT float64) float64 {
	lambda := sc.SunGeocentricLongitude(jd, deltaT, "Appa")
	beta := sc.SunGeocentricLatitude(jd, deltaT, "Appa")
	epsilon := sc.Nt.ObliquityOfEcliptic(jd)

	alphaFK5 := sc.Mf.Mod(
		sc.Mf.Deg(
			math.Atan2(
				math.Sin(sc.Mf.Rad(lambda))*math.Cos(sc.Mf.Rad(epsilon))-
					math.Tan(sc.Mf.Rad(beta))*math.Sin(sc.Mf.Rad(epsilon)),
				math.Cos(sc.Mf.Rad(lambda)),
			),
		),
		360,
	)

	return alphaFK5
}

func (sc *SunCalculator) SunGeocentricDeclination(jd float64, deltaT float64) float64 {
	lambda := sc.SunGeocentricLongitude(jd, deltaT, "Appa")
	beta := sc.SunGeocentricLatitude(jd, deltaT, "Appa")
	epsilon := sc.Nt.ObliquityOfEcliptic(jd)

	deltaFK5 := sc.Mf.Deg(
		math.Asin(
			math.Sin(sc.Mf.Rad(beta))*math.Cos(sc.Mf.Rad(epsilon)) +
				math.Cos(sc.Mf.Rad(beta))*math.Sin(sc.Mf.Rad(epsilon))*math.Sin(sc.Mf.Rad(lambda)),
		),
	)

	return deltaFK5
}

func (sc *SunCalculator) GreenwichMeanSiderialTime(jd float64) float64 {
	t := sc.JulianDay.Jc(jd)
	// CATATAN (Go): konversi float64(...) mencegah compiler arm64 menggabungkan perkalian & penjumlahan menjadi
	// FMA. Suku ini bernilai ~1e8 derajat, jadi selisih 1 ULP (~1.5e-8°) terbawa ke sudut jam/tinggi Bulan dan
	// melampaui toleransi fixture (mis. jd 2086302.5).
	gmst := sc.Mf.Mod(
		280.46061837+
			float64(360.98564736629*(jd-2451545.0))+
			0.000387933*math.Pow(t, 2.0)-
			(math.Pow(t, 3)/38710000),
		360,
	)
	return gmst
}

func (sc *SunCalculator) GreenwichApparentSiderialTime(jd float64, deltaT float64) float64 {
	gmst := sc.GreenwichMeanSiderialTime(jd)
	dPsi := sc.Nt.NutationInLongitude(jd)
	eps := sc.Nt.ObliquityOfEcliptic(jd)
	gast := sc.Mf.Mod(gmst+dPsi*math.Cos(sc.Mf.Rad(eps)), 360.0)
	return gast
}

func (sc *SunCalculator) LocalApparentSiderialTime(jd float64, deltaT float64, gLon float64) float64 {
	gast := sc.GreenwichApparentSiderialTime(jd, deltaT)
	last := sc.Mf.Mod(gast+gLon, 360.0)
	return last
}

func (sc *SunCalculator) SunGeocentricGreenwichHourAngle(jd float64, deltaT float64) float64 {
	gast := sc.GreenwichApparentSiderialTime(jd, deltaT)
	alpha := sc.SunGeocentricRightAscension(jd, deltaT)
	gha := sc.Mf.Mod(gast-alpha, 360.0)
	return gha
}

func (sc *SunCalculator) SunGeocentricLocalHourAngle(jd float64, deltaT float64, gLon float64) float64 {
	gast := sc.GreenwichApparentSiderialTime(jd, deltaT)
	alpha := sc.SunGeocentricRightAscension(jd, deltaT)
	lhaFK5 := sc.Mf.Mod(gast+gLon-alpha, 360.0)
	return lhaFK5
}

func (sc *SunCalculator) SunGeocentricAzimuth(jd float64, deltaT float64, gLon float64, gLat float64) float64 {
	lha := sc.SunGeocentricLocalHourAngle(jd, deltaT, gLon)
	dec := sc.SunGeocentricDeclination(jd, deltaT)
	azm := sc.Mf.Mod(
		sc.Mf.Deg(
			math.Atan2(
				math.Sin(sc.Mf.Rad(lha)),
				math.Cos(sc.Mf.Rad(lha))*math.Sin(sc.Mf.Rad(gLat))-
					math.Tan(sc.Mf.Rad(dec))*math.Cos(sc.Mf.Rad(gLat)),
			),
		)+
			180,
		360,
	)
	return azm
}

func (sc *SunCalculator) SunGeocentricAltitude(jd float64, deltaT float64, gLon float64, gLat float64) float64 {
	lha := sc.SunGeocentricLocalHourAngle(jd, deltaT, gLon)
	dec := sc.SunGeocentricDeclination(jd, deltaT)
	alt := sc.Mf.Deg(
		math.Asin(
			math.Sin(sc.Mf.Rad(gLat))*math.Sin(sc.Mf.Rad(dec)) +
				math.Cos(sc.Mf.Rad(gLat))*math.Cos(sc.Mf.Rad(dec))*math.Cos(sc.Mf.Rad(lha)),
		),
	)
	return alt
}

func (sc *SunCalculator) SunGeocentricSemidiameter(jd float64, deltaT float64) float64 {
	r := sc.EarthRadiusVector(jd)
	s0 := 15 + 59.63/60 // 15'59.63" dalam menit
	s := (s0 / r) / 60  // hasil dalam derajat
	return s
}

func (sc *SunCalculator) SunEquatorialHorizontalParallax(jd float64, deltaT float64) float64 {
	er := sc.EarthRadiusVector(jd)
	phi := 8.794 / (er * 3600) // hasil dalam derajat
	return phi
}

func (sc *SunCalculator) TermU(gLat float64) float64 {
	u := math.Atan(0.99664719 * math.Tan(sc.Mf.Rad(gLat)))
	return u
}

func (sc *SunCalculator) TermX(gLat float64, elev float64) float64 {
	u := sc.TermU(gLat)
	x := math.Cos(u) + (elev/6378140)*math.Cos(sc.Mf.Rad(gLat))
	return x
}

func (sc *SunCalculator) TermY(gLat float64, elev float64) float64 {
	u := sc.TermU(gLat)
	y := 0.99664719*math.Sin(u) + (elev/6378140)*math.Sin(sc.Mf.Rad(gLat))
	return y
}

func (sc *SunCalculator) TermN(jd float64, deltaT float64, gLon float64, gLat float64, elev float64) float64 {
	lambda := sc.SunGeocentricLongitude(jd, deltaT, "Appa")
	beta := sc.SunGeocentricLatitude(jd, deltaT, "Appa")
	theta := sc.LocalApparentSiderialTime(jd, deltaT, gLon)
	x := sc.TermX(gLat, elev)
	phi := sc.SunEquatorialHorizontalParallax(jd, deltaT)
	n :=
		math.Cos(sc.Mf.Rad(lambda))*math.Cos(sc.Mf.Rad(beta)) -
			x*math.Sin(sc.Mf.Rad(phi))*math.Cos(sc.Mf.Rad(theta))
	return n
}

func (sc *SunCalculator) ParallaxInTheSunRightAscension(jd float64, deltaT float64, gLon float64, gLat float64, elev float64) float64 {
	x := sc.TermX(gLat, elev)
	phi := sc.SunEquatorialHorizontalParallax(jd, deltaT)
	ha := sc.SunGeocentricLocalHourAngle(jd, deltaT, gLon)
	dec := sc.SunGeocentricDeclination(jd, deltaT)
	dAlpha := sc.Mf.Deg(
		math.Atan2(
			-x*math.Sin(sc.Mf.Rad(phi))*math.Sin(sc.Mf.Rad(ha)),
			math.Cos(sc.Mf.Rad(dec))-x*math.Sin(sc.Mf.Rad(phi))*math.Cos(sc.Mf.Rad(ha)),
		),
	)
	return dAlpha
}

func (sc *SunCalculator) ParallaxInTheSunAltitude(jd float64, deltaT float64, gLon float64, gLat float64, elev float64) float64 {
	h := sc.SunGeocentricAltitude(jd, deltaT, gLon, gLat)
	y := sc.TermY(gLat, elev)
	x := sc.TermX(gLat, elev)
	phi := sc.SunEquatorialHorizontalParallax(jd, deltaT)
	// CATATAN: Meeus (dan versi Bulan) memakai asin; Dart memakai sin di sini — dipertahankan.
	P := sc.Mf.Deg(
		math.Sin(math.Sqrt(y*y+x*x) * math.Sin(sc.Mf.Rad(phi)) * math.Cos(sc.Mf.Rad(h))),
	)
	return P
}

func (sc *SunCalculator) AtmosphericRefractionFromAirlessAltitude(airlessAltitude float64, pressure float64, temperature float64) float64 {
	h := airlessAltitude
	P := pressure
	t := temperature
	return (1.02/
		math.Tan(sc.Mf.Rad(h+10.3/(h+5.11)))*
		P/
		1010*
		283/
		(273+t) +
		0.0019279204034639303) /
		60
}

func (sc *SunCalculator) SunTopocentricLongitude(jd float64, deltaT float64, gLon float64, gLat float64, elev float64) float64 {
	lambda := sc.SunGeocentricLongitude(jd, deltaT, "Appa")
	beta := sc.SunGeocentricLatitude(jd, deltaT, "Appa")
	phi := sc.SunEquatorialHorizontalParallax(jd, deltaT)
	theta := sc.LocalApparentSiderialTime(jd, deltaT, gLon)
	eps := sc.Nt.ObliquityOfEcliptic(jd)
	x := sc.TermX(gLat, elev)
	y := sc.TermY(gLat, elev)
	n := sc.TermN(jd, deltaT, gLon, gLat, elev)

	lmbdP := sc.Mf.Mod(
		sc.Mf.Deg(
			math.Atan2(
				(math.Sin(sc.Mf.Rad(lambda))*math.Cos(sc.Mf.Rad(beta))-
					math.Sin(sc.Mf.Rad(phi))*
						(y*math.Sin(sc.Mf.Rad(eps))+
							x*math.Cos(sc.Mf.Rad(eps))*math.Sin(sc.Mf.Rad(theta)))),
				n,
			),
		),
		360,
	)
	return lmbdP
}

func (sc *SunCalculator) SunTopocentricLatitude(jd float64, deltaT float64, gLon float64, gLat float64, elev float64) float64 {
	lmbdP := sc.SunTopocentricLongitude(jd, deltaT, gLon, gLat, elev)
	beta := sc.SunGeocentricLatitude(jd, deltaT, "Appa")
	phi := sc.SunEquatorialHorizontalParallax(jd, deltaT)
	theta := sc.LocalApparentSiderialTime(jd, deltaT, gLon)
	eps := sc.Nt.ObliquityOfEcliptic(jd)
	x := sc.TermX(gLat, elev)
	y := sc.TermY(gLat, elev)
	n := sc.TermN(jd, deltaT, gLon, gLat, elev)

	btaP := sc.Mf.Deg(
		math.Atan(
			math.Cos(sc.Mf.Rad(lmbdP)) *
				(math.Sin(sc.Mf.Rad(beta)) -
					math.Sin(sc.Mf.Rad(phi))*
						(y*math.Cos(sc.Mf.Rad(eps))-
							x*math.Sin(sc.Mf.Rad(eps))*math.Sin(sc.Mf.Rad(theta)))) /
				n,
		),
	)
	return btaP
}

func (sc *SunCalculator) SunTopocentricRightAscension(jd float64, deltaT float64, gLon float64, gLat float64, elev float64) float64 {
	alpha := sc.SunGeocentricRightAscension(jd, deltaT)
	dAlpha := sc.ParallaxInTheSunRightAscension(
		jd,
		deltaT,
		gLon,
		gLat,
		elev,
	)
	alphP := alpha + dAlpha
	return alphP
}

func (sc *SunCalculator) SunTopocentricDeclination(jd float64, deltaT float64, gLon float64, gLat float64, elev float64) float64 {
	dec := sc.SunGeocentricDeclination(jd, deltaT)
	y := sc.TermY(gLat, elev)
	x := sc.TermX(gLat, elev)
	phi := sc.SunEquatorialHorizontalParallax(jd, deltaT)
	dAlph := sc.ParallaxInTheSunRightAscension(jd, deltaT, gLon, gLat, elev)
	ha := sc.SunGeocentricLocalHourAngle(jd, deltaT, gLon)

	dltP := sc.Mf.Deg(
		math.Atan2(
			(math.Sin(sc.Mf.Rad(dec))-y*math.Sin(sc.Mf.Rad(phi)))*math.Cos(sc.Mf.Rad(dAlph)),
			math.Cos(sc.Mf.Rad(dec))-x*math.Sin(sc.Mf.Rad(phi))*math.Cos(sc.Mf.Rad(ha)),
		),
	)

	return dltP
}

func (sc *SunCalculator) SunTopocentricGreenwichHourAngle(jd float64, deltaT float64, gLon float64, gLat float64, elev float64) float64 {
	gast := sc.GreenwichApparentSiderialTime(jd, deltaT)
	alpha := sc.SunTopocentricRightAscension(jd, deltaT, gLon, gLat, elev)
	gha := sc.Mf.Mod(gast-alpha, 360.0)
	return gha
}

func (sc *SunCalculator) SunTopocentricLocalHourAngel(jd float64, deltaT float64, gLon float64, gLat float64, elev float64) float64 {
	lha := sc.SunGeocentricLocalHourAngle(jd, deltaT, gLon)
	dAlph := sc.ParallaxInTheSunRightAscension(jd, deltaT, gLon, gLat, elev)
	lhaP := lha - dAlph
	return lhaP
}

func (sc *SunCalculator) SunTopocentricAzimuth(jd float64, deltaT float64, gLon float64, gLat float64, elev float64) float64 {
	lhaP := sc.SunTopocentricLocalHourAngel(jd, deltaT, gLon, gLat, elev)
	dltP := sc.SunTopocentricDeclination(jd, deltaT, gLon, gLat, elev)

	azmP := sc.Mf.Mod(
		sc.Mf.Deg(
			math.Atan2(
				math.Sin(sc.Mf.Rad(lhaP)),
				math.Cos(sc.Mf.Rad(lhaP))*math.Sin(sc.Mf.Rad(gLat))-
					math.Tan(sc.Mf.Rad(dltP))*math.Cos(sc.Mf.Rad(gLat)),
			),
		)+
			180,
		360,
	)

	return azmP
}

func (sc *SunCalculator) SunTopocentricAltitude(jd float64, deltaT float64, gLon float64, gLat float64, elev float64, pres float64, temp float64, opt string) float64 {
	dec := sc.SunTopocentricDeclination(jd, deltaT, gLon, gLat, elev)
	lha := sc.SunTopocentricLocalHourAngel(jd, deltaT, gLon, gLat, elev)
	dip := 1.75 / 60 * math.Sqrt(elev)
	sdm := sc.SunTopocentricSemidiameter(jd, deltaT, gLon, gLat, elev)

	//h := sc.SunGeocentricAltitude(jd, deltaT, gLon, gLat)

	//Airless Altitude
	htc := sc.Mf.Deg(
		math.Asin(
			math.Sin(sc.Mf.Rad(gLat))*math.Sin(sc.Mf.Rad(dec)) +
				math.Cos(sc.Mf.Rad(gLat))*math.Cos(sc.Mf.Rad(dec))*math.Cos(sc.Mf.Rad(lha)),
		),
	) //center

	htu := htc + sdm //upper
	htl := htc - sdm //Lower

	//Refraksi Upper,Center dan Lower
	rhtu := sc.AtmosphericRefractionFromAirlessAltitude(htu, pres, temp)
	rhtc := sc.AtmosphericRefractionFromAirlessAltitude(htc, pres, temp)
	rhtl := sc.AtmosphericRefractionFromAirlessAltitude(htl, pres, temp)

	//Apparent Altitude
	htau := htu + rhtu
	htac := htc + rhtc
	htal := htl + rhtl

	//observered Altitude

	htou := htau + dip
	htoc := htac + dip
	htol := htal + dip

	switch opt {
	case "htu":
		return htu
	case "htc":
		return htc
	case "htl":
		return htl

	case "htau":
		return htau
	case "htac":
		return htac
	case "htal":
		return htal

	case "htou":
		return htou
	case "htoc":
		return htoc
	case "htol":
		return htol
	default:
		return htc
	}
}

func (sc *SunCalculator) SunTopocentricSemidiameter(jd float64, deltaT float64, gLon float64, gLat float64, elev float64) float64 {
	lmbdP := sc.SunTopocentricLongitude(jd, deltaT, gLon, gLat, elev)
	betaP := sc.SunTopocentricLatitude(jd, deltaT, gLon, gLat, elev)
	s := sc.SunGeocentricSemidiameter(jd, deltaT)
	n := sc.TermN(jd, deltaT, gLon, gLat, elev)

	sP := sc.Mf.Deg(
		math.Asin(math.Cos(sc.Mf.Rad(lmbdP)) * math.Cos(sc.Mf.Rad(betaP)) * math.Sin(sc.Mf.Rad(s)) / n),
	)

	return sP
}

func (sc *SunCalculator) EquationOfTime(jd float64, deltaT float64) float64 {
	jde := jd + deltaT/86400
	t := sc.JulianDay.Jc(jde)
	tau := sc.JulianDay.Jm(t)

	alpha := sc.SunGeocentricRightAscension(jd, deltaT)
	dPsi := sc.Nt.NutationInLongitude(jd)
	epsln := sc.Nt.ObliquityOfEcliptic(jd)

	lo := sc.Mf.Mod(
		280.4664567+
			360007.6982779*tau+
			0.03032028*math.Pow(tau, 2.0)+
			math.Pow(tau, 3.0)/49931-
			math.Pow(tau, 4.0)/15300-
			math.Pow(tau, 5.0)/2000000,
		360,
	)

	e := lo - 0.0057183 - alpha + dPsi*math.Cos(sc.Mf.Rad(epsln))

	if (math.Abs(e) * 4) < 20 {
		e = e / 15
	} else if (math.Abs(e)*4 >= 20) && (e > 0) {
		e = e/15 - 24
	} else if (math.Abs(e)*4 >= 20) && (e < 0) {
		e = e/15 + 24
	} else {
		e = e / 15
	}

	return e
}

func (sc *SunCalculator) JdGhurubSyams(jdNM float64, gLat float64, gLon float64, gAlt float64, tmZn float64) float64 {
	var cjdn float64
	jdGS := 0.0
	var jdEGS float64
	var dltS float64
	var sdS float64
	var eot float64
	var rfS float64
	var dip float64
	var altTS float64
	var coshaS float64
	var haS float64
	var kwd float64
	jSunSet := 17.0

	// ✅ FIX: Konversi jdNM ke local calendar day
	cjdn = math.Floor(jdNM + 0.5 + tmZn/24.0)

	for itr := 1; itr <= 2; itr++ {
		// jdGS tetap dalam UT: LCT - tmZn
		jdGS = cjdn - 0.5 + (jSunSet-tmZn)/24.0
		jdEGS = jdGS + sc.Dt.DeltaT(jdGS)/86400.0

		dltS = sc.SunGeocentricDeclination(jdEGS, 0)
		sdS = sc.SunGeocentricSemidiameter(jdEGS, 0)
		eot = sc.EquationOfTime(jdEGS, 0)

		rfS = 34.16 / 60.0
		dip = 2.1 * math.Sqrt(gAlt) / 60.0
		altTS = -(sdS + rfS + dip - 0.0024)

		coshaS =
			(math.Sin(sc.Mf.Rad(altTS)) - math.Sin(sc.Mf.Rad(gLat))*math.Sin(sc.Mf.Rad(dltS))) /
				(math.Cos(sc.Mf.Rad(gLat)) * math.Cos(sc.Mf.Rad(dltS)))

		if math.Abs(coshaS) < 1 {
			haS = sc.Mf.Deg(math.Acos(coshaS))
			kwd = gLon/15.0 - tmZn
			jSunSet = haS/15.0 + 12.0 - eot - kwd
			jdGS = cjdn - 0.5 + (jSunSet-tmZn)/24.0
		} else {
			jdGS = 0.0
		}
	}

	return jdGS
}

func (sc *SunCalculator) JdGhurubSyams2(jdNM float64, gLat float64, gLon float64, gAlt float64, tmZn float64) float64 {
	var cjdn float64
	jdGS := 0.0
	var jdEGS float64
	var dltS float64
	var sdS float64
	var eot float64
	var rfS float64
	var dip float64
	var altTS float64
	var coshaS float64
	var haS float64
	var kwd float64
	jSunSet := 17.0

	// ✅ FIX: Konversi jdNM ke local calendar day
	// CATATAN: berbeda dari jdGhurubSyams, tanggal kalender diambil dari jdNM (UT) tanpa tmZn.
	cjdn = math.Floor(jdNM + 0.5 + 0.0/24.0)

	for itr := 1; itr <= 2; itr++ {
		// jdGS tetap dalam UT: LCT - tmZn
		jdGS = cjdn - 0.5 + (jSunSet-tmZn)/24.0
		jdEGS = jdGS + sc.Dt.DeltaT(jdGS)/86400.0

		dltS = sc.SunGeocentricDeclination(jdEGS, 0)
		sdS = sc.SunGeocentricSemidiameter(jdEGS, 0)
		eot = sc.EquationOfTime(jdEGS, 0)

		rfS = 34.16 / 60.0
		dip = 2.1 * math.Sqrt(gAlt) / 60.0
		altTS = -(sdS + rfS + dip - 0.0024)

		coshaS =
			(math.Sin(sc.Mf.Rad(altTS)) - math.Sin(sc.Mf.Rad(gLat))*math.Sin(sc.Mf.Rad(dltS))) /
				(math.Cos(sc.Mf.Rad(gLat)) * math.Cos(sc.Mf.Rad(dltS)))

		if math.Abs(coshaS) < 1 {
			haS = sc.Mf.Deg(math.Acos(coshaS))
			kwd = gLon/15.0 - tmZn
			jSunSet = haS/15.0 + 12.0 - eot - kwd
			jdGS = cjdn - 0.5 + (jSunSet-tmZn)/24.0
		} else {
			jdGS = 0.0
		}
	}

	return jdGS
}
