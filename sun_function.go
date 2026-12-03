package persistimes

import (
	"math"
	"sync"
)

// SunFunction: port SunFunction (persis_times/lib/src/core/astronomy/sun_function.dart). Posisi Matahari VSOP87D,
// koreksi FK5, nutasi, aberasi, paralaks, refraksi, dan ghurub. Nilai nol siap dipakai (var sf SunFunction).
//
// Seperti Java/Dart, SunFunction menyimpan cache 1-slot (hasil terakhir L, B, R per jde) sehingga method-nya
// memakai receiver pointer dan satu nilai SunFunction tidak aman dipakai bersamaan dari beberapa goroutine;
// buat satu nilai per goroutine.
type SunFunction struct {
	Mf        MathFunction
	JulianDay JulianDay
	Nt        NutationAndObliquity
	Dt        DynamicalTime

	// ═══════════════════════════════════════════════════════════════
	// ── CACHE STORAGE (BARU) ─────────────────────────────────────────
	// Cache hanya menyimpan hasil TERAKHIR per method (L, B, R),
	// di-key berdasarkan jde = jd + deltaT/86400.
	// ═══════════════════════════════════════════════════════════════
	cacheJdeL float64
	cacheL    *float64

	cacheJdeB float64
	cacheB    *float64

	cacheJdeR float64
	cacheR    *float64
}

// ── Data series VSOP87 (TS: field instance; Java: tabel statis, dimuat sekali) ────
// sunFunctionData: tabel SunFunction (Java: field static dimuat saat class-init). Di Go dimuat malas pada pemakaian
// pertama lewat sunFunctionTables supaya import paket tidak langsung memuat data; aman lintas goroutine.
type sunFunctionData struct {
	l00, l01, l02, l03, l04, l05, b00, b01, b02, b03, b04, r00, r01, r02, r03, r04, r05 [][]float64
}

var sunFunctionTables = sync.OnceValue(func() *sunFunctionData {
	return &sunFunctionData{
		l00: dataTable("SunDataL00", "vsop87MtL0"),
		l01: dataTable("SunDataL01", "vsop87MtL1"),
		l02: dataTable("SunDataL02", "vsop87MtL2"),
		l03: dataTable("SunDataL03", "vsop87MtL3"),
		l04: dataTable("SunDataL04", "vsop87MtL4"),
		l05: dataTable("SunDataL05", "vsop87MtL5"),
		b00: dataTable("SunDataB00", "vsop87MtB0"),
		b01: dataTable("SunDataB01", "vsop87MtB1"),
		b02: dataTable("SunDataB02", "vsop87MtB2"),
		b03: dataTable("SunDataB03", "vsop87MtB3"),
		b04: dataTable("SunDataB04", "vsop87MtB4"),
		r00: dataTable("SunDataR00", "vsop87MtR0"),
		r01: dataTable("SunDataR01", "vsop87MtR1"),
		r02: dataTable("SunDataR02", "vsop87MtR2"),
		r03: dataTable("SunDataR03", "vsop87MtR3"),
		r04: dataTable("SunDataR04", "vsop87MtR4"),
		r05: dataTable("SunDataR05", "vsop87MtR5"),
	}
})

// ═══════════════════════════════════════════════════════════════
// earthHeliocentricLongitude — DENGAN CACHE
// ═══════════════════════════════════════════════════════════════
func (sf *SunFunction) EarthHeliocentricLongitude(jd, deltaT float64) float64 {
	tb := sunFunctionTables()
	jde := jd + deltaT/86400.0 // waktu dalam Dynamical Time (TD)

	// ✅ Cek cache dulu
	if sf.cacheL != nil && sf.cacheJdeL == jde {
		return *sf.cacheL
	}

	t := sf.JulianDay.Jc(jde)
	tau := sf.JulianDay.Jm(t)

	// L0 = 559 terms
	l000sum := 0.0
	for i := 0; i < 559; i++ {
		l000sum += tb.l00[i][0] * math.Cos(tb.l00[i][1]+tb.l00[i][2]*tau)
	}

	// L1 = 341 terms
	l001sum := 0.0
	for i := 0; i < 341; i++ {
		l001sum += tb.l01[i][0] * math.Cos(tb.l01[i][1]+tb.l01[i][2]*tau)
	}

	// L2 = 142 terms
	l002sum := 0.0
	for i := 0; i < 142; i++ {
		l002sum += tb.l02[i][0] * math.Cos(tb.l02[i][1]+tb.l02[i][2]*tau)
	}

	// L3 = 22 terms
	l003sum := 0.0
	for i := 0; i < 22; i++ {
		l003sum += tb.l03[i][0] * math.Cos(tb.l03[i][1]+tb.l03[i][2]*tau)
	}

	// L4 = 11 terms
	l004sum := 0.0
	for i := 0; i < 11; i++ {
		l004sum += tb.l04[i][0] * math.Cos(tb.l04[i][1]+tb.l04[i][2]*tau)
	}

	// L5 = 5 terms
	l005sum := 0.0
	for i := 0; i < 5; i++ {
		l005sum += tb.l05[i][0] * math.Cos(tb.l05[i][1]+tb.l05[i][2]*tau)
	}

	l := sf.Mf.Mod(
		sf.Mf.Deg(
			l000sum+
				l001sum*tau+
				l002sum*math.Pow(tau, 2.0)+
				l003sum*math.Pow(tau, 3.0)+
				l004sum*math.Pow(tau, 4.0)+
				l005sum*math.Pow(tau, 5.0),
		),
		360.0,
	)

	// ✅ Simpan ke cache sebelum return
	sf.cacheJdeL = jde
	sf.cacheL = &l
	return l
}

// ═══════════════════════════════════════════════════════════════
// earthHeliocentricLatitude — DENGAN CACHE
// ═══════════════════════════════════════════════════════════════
func (sf *SunFunction) EarthHeliocentricLatitude(jd, deltaT float64) float64 {
	tb := sunFunctionTables()
	jde := jd + deltaT/86400.0

	// ✅ Cek cache dulu
	if sf.cacheB != nil && sf.cacheJdeB == jde {
		return *sf.cacheB
	}

	t := sf.JulianDay.Jc(jde)
	tau := sf.JulianDay.Jm(t)

	// b0 = 184 terms
	b00sum := 0.0
	for i := 0; i < 184; i++ {
		b00sum += tb.b00[i][0] * math.Cos(tb.b00[i][1]+tb.b00[i][2]*tau)
	}

	// b1 = 99 terms
	b01sum := 0.0
	for i := 0; i < 99; i++ {
		b01sum += tb.b01[i][0] * math.Cos(tb.b01[i][1]+tb.b01[i][2]*tau)
	}

	// b2 = 49 terms
	b02sum := 0.0
	for i := 0; i < 49; i++ {
		b02sum += tb.b02[i][0] * math.Cos(tb.b02[i][1]+tb.b02[i][2]*tau)
	}

	// b3 = 11 terms
	b03sum := 0.0
	for i := 0; i < 11; i++ {
		b03sum += tb.b03[i][0] * math.Cos(tb.b03[i][1]+tb.b03[i][2]*tau)
	}

	// b4 = 5 terms
	b04sum := 0.0
	for i := 0; i < 5; i++ {
		b04sum += tb.b04[i][0] * math.Cos(tb.b04[i][1]+tb.b04[i][2]*tau)
	}

	b := sf.Mf.Deg(
		b00sum +
			b01sum*tau +
			b02sum*math.Pow(tau, 2) +
			b03sum*math.Pow(tau, 3) +
			b04sum*math.Pow(tau, 4),
	)

	// ✅ Simpan ke cache sebelum return
	sf.cacheJdeB = jde
	sf.cacheB = &b
	return b
}

// ═══════════════════════════════════════════════════════════════
// earthRadiusVector — DENGAN CACHE
// ═══════════════════════════════════════════════════════════════
func (sf *SunFunction) EarthRadiusVector(jd, deltaT float64) float64 {
	tb := sunFunctionTables()
	jde := jd + deltaT/86400

	// ✅ Cek cache dulu
	if sf.cacheR != nil && sf.cacheJdeR == jde {
		return *sf.cacheR
	}

	t := sf.JulianDay.Jc(jde)
	tau := sf.JulianDay.Jm(t)

	// R0 = 526 terms
	r000sum := 0.0
	for i := 0; i < 526; i++ {
		r000sum += tb.r00[i][0] * math.Cos(tb.r00[i][1]+tb.r00[i][2]*tau)
	}

	// R1 = 292 terms
	r001sum := 0.0
	for i := 0; i < 292; i++ {
		r001sum += tb.r01[i][0] * math.Cos(tb.r01[i][1]+tb.r01[i][2]*tau)
	}

	// R2 = 139 terms
	r002sum := 0.0
	for i := 0; i < 139; i++ {
		r002sum += tb.r02[i][0] * math.Cos(tb.r02[i][1]+tb.r02[i][2]*tau)
	}

	// R3 = 27 terms
	r003sum := 0.0
	for i := 0; i < 27; i++ {
		r003sum += tb.r03[i][0] * math.Cos(tb.r03[i][1]+tb.r03[i][2]*tau)
	}

	// R4 = 10 terms
	r004sum := 0.0
	for i := 0; i < 10; i++ {
		r004sum += tb.r04[i][0] * math.Cos(tb.r04[i][1]+tb.r04[i][2]*tau)
	}

	// R5 = 3 terms
	r005sum := 0.0
	for i := 0; i < 3; i++ {
		r005sum += tb.r05[i][0] * math.Cos(tb.r05[i][1]+tb.r05[i][2]*tau)
	}

	r :=
		r000sum +
			r001sum*tau +
			r002sum*math.Pow(tau, 2) +
			r003sum*math.Pow(tau, 3) +
			r004sum*math.Pow(tau, 4) +
			r005sum*math.Pow(tau, 5)

	// ✅ Simpan ke cache sebelum return
	sf.cacheJdeR = jde
	sf.cacheR = &r
	return r
}

func (sf *SunFunction) SunGeocentricLongitude(jd, deltaT float64, optional string) float64 {
	l := sf.EarthHeliocentricLongitude(jd, deltaT)
	b := sf.EarthHeliocentricLatitude(jd, deltaT)
	theta := sf.Mf.Mod(l+180, 360)
	beta := -b

	jde := jd + deltaT/86400
	t := sf.JulianDay.Jc(jde)

	lmbdP := sf.Mf.Mod(theta-1.397*t-0.00031*t*t, 360.0)
	dltTh :=
		(-0.09033 +
			0.03916*
				(math.Cos(sf.Mf.Rad(lmbdP))+math.Sin(sf.Mf.Rad(lmbdP)))*
				math.Tan(sf.Mf.Rad(beta))) /
			3600
	thtaFK5 := theta + dltTh

	dltPsi := sf.Nt.NutationInLongitude(jd, deltaT)
	aberr := sf.SunAberration(jd, deltaT) / 3600.0
	lambd := sf.Mf.Mod(thtaFK5+dltPsi+aberr, 360.0)

	switch optional {
	case "True":
		return thtaFK5
	case "Appa":
		return lambd
	default:
		return lambd
	}
}

func (sf *SunFunction) SunGeocentricLatitude(jd, deltaT float64) float64 {
	l := sf.EarthHeliocentricLongitude(jd, deltaT)
	b := sf.EarthHeliocentricLatitude(jd, deltaT)
	theta := sf.Mf.Mod(l+180, 360)
	beta := -b

	jde := jd + deltaT/86400
	t := sf.JulianDay.Jce(jde)

	lambdP := theta - 1.397*t - 0.00031*t*t
	dltBta :=
		(0.03916 * (math.Cos(sf.Mf.Rad(lambdP)) - math.Sin(sf.Mf.Rad(lambdP)))) /
			3600

	btaFk5 := beta + dltBta
	return btaFk5
}

func (sf *SunFunction) SunGeocentricDistance(jd, deltaT float64, opt string) float64 {
	r := sf.EarthRadiusVector(jd, deltaT)
	rAU := r
	rKM := r * 149597870.7
	rER := r * 149597870.7 / 6371

	switch opt {
	case "AU":
		return rAU
	case "KM":
		return rKM
	case "ER":
		return rER
	default:
		return rAU
	}
}

func (sf *SunFunction) SunAberration(jd, deltaT float64) float64 {
	jde := jd + deltaT/86400.0
	t := sf.JulianDay.Jc(jde)
	tau := sf.JulianDay.Jm(t)

	// dL (Δλ) dari VSOP87D, satuan arcseconds
	dL :=
		3548.330 +
			118.568*math.Sin(sf.Mf.Rad(87.5287+359993.7286*tau)) +
			2.476*math.Sin(sf.Mf.Rad(85.0561+719987.4571*tau)) +
			1.376*math.Sin(sf.Mf.Rad(27.8502+4452671.1152*tau)) +
			0.119*math.Sin(sf.Mf.Rad(73.1375+450368.8564*tau)) +
			0.114*math.Sin(sf.Mf.Rad(337.2264+329644.6718*tau)) +
			0.086*math.Sin(sf.Mf.Rad(222.5400+659289.3436*tau)) +
			0.078*math.Sin(sf.Mf.Rad(162.8136+9224659.7915*tau)) +
			0.054*math.Sin(sf.Mf.Rad(82.5823+1079981.1857*tau)) +
			0.052*math.Sin(sf.Mf.Rad(171.5189+225184.4282*tau)) +
			0.034*math.Sin(sf.Mf.Rad(30.3214+4092677.3866*tau)) +
			0.033*math.Sin(sf.Mf.Rad(119.8105+337181.4711*tau)) +
			0.023*math.Sin(sf.Mf.Rad(247.5418+299295.6151*tau)) +
			0.023*math.Sin(sf.Mf.Rad(325.1526+315559.5560*tau)) +
			0.021*math.Sin(sf.Mf.Rad(155.1241+675553.2846*tau)) +
			7.311*tau*math.Sin(sf.Mf.Rad(333.4515+359993.7286*tau)) +
			0.305*tau*math.Sin(sf.Mf.Rad(330.9814+719987.4571*tau)) +
			0.010*tau*math.Sin(sf.Mf.Rad(328.5170+1079981.1857*tau)) +
			0.309*tau*tau*math.Sin(sf.Mf.Rad(241.4518+359993.7286*tau)) +
			0.021*tau*tau*math.Sin(sf.Mf.Rad(205.0482+719987.4571*tau)) +
			0.004*tau*tau*math.Sin(sf.Mf.Rad(297.8610+4452671.1152*tau)) +
			0.010*
				tau*
				tau*
				tau*
				math.Sin(sf.Mf.Rad(154.7066+359993.7286*tau))

	// jarak Matahari (dalam AU)
	r := sf.SunGeocentricDistance(jd, deltaT, "AU")

	// hasil dalam arcseconds
	abr := -0.005775518 * r * dL

	// kalau mau dijadikan derajat, tinggal abr / 3600
	return abr
}

func (sf *SunFunction) SunGeocentricRightAscension(jd, deltaT float64) float64 {
	lambda := sf.SunGeocentricLongitude(jd, deltaT, "Appa")
	beta := sf.SunGeocentricLatitude(jd, deltaT)
	epsilon := sf.Nt.TrueObliquityOfEcliptic(jd, deltaT)

	alphaFK5 := sf.Mf.Mod(
		sf.Mf.Deg(
			math.Atan2(
				math.Sin(sf.Mf.Rad(lambda))*math.Cos(sf.Mf.Rad(epsilon))-
					math.Tan(sf.Mf.Rad(beta))*math.Sin(sf.Mf.Rad(epsilon)),
				math.Cos(sf.Mf.Rad(lambda)),
			),
		),
		360,
	)

	return alphaFK5
}

func (sf *SunFunction) SunGeocentricDeclination(jd, deltaT float64) float64 {
	lambda := sf.SunGeocentricLongitude(jd, deltaT, "Appa")
	beta := sf.SunGeocentricLatitude(jd, deltaT)
	epsilon := sf.Nt.TrueObliquityOfEcliptic(jd, deltaT)

	deltaFK5 := sf.Mf.Deg(
		math.Asin(
			math.Sin(sf.Mf.Rad(beta))*math.Cos(sf.Mf.Rad(epsilon)) +
				math.Cos(sf.Mf.Rad(beta))*
					math.Sin(sf.Mf.Rad(epsilon))*
					math.Sin(sf.Mf.Rad(lambda)),
		),
	)

	return deltaFK5
}

func (sf *SunFunction) GreenwichMeanSiderialTime(jd float64) float64 {
	t := sf.JulianDay.Jc(jd)
	// CATATAN Go: float64(...) mencegah arm64 menggabungkan 280.46… + 360.98…*(jd−J2000) menjadi FMA. Suku ini
	// bernilai ~1e8 sehingga selisih pembulatan FMA (≈1,5e-8°) melewati toleransi fixture untuk jd jauh dari J2000.
	gmst := sf.Mf.Mod(
		280.46061837+
			float64(360.98564736629*(jd-2451545.0))+
			float64(0.000387933*math.Pow(t, 2.0))-
			(math.Pow(t, 3)/38710000),
		360,
	)
	return gmst
}

func (sf *SunFunction) GreenwichApparentSiderialTime(jd, deltaT float64) float64 {
	gmst := sf.GreenwichMeanSiderialTime(jd)
	dPsi := sf.Nt.NutationInLongitude(jd, deltaT)
	eps := sf.Nt.TrueObliquityOfEcliptic(jd, deltaT)
	gast := sf.Mf.Mod(gmst+dPsi*math.Cos(sf.Mf.Rad(eps)), 360.0)
	return gast
}

func (sf *SunFunction) LocalApparentSiderialTime(jd, deltaT, gLon float64) float64 {
	gast := sf.GreenwichApparentSiderialTime(jd, deltaT)
	last := sf.Mf.Mod(gast+gLon, 360.0)
	return last
}

func (sf *SunFunction) SunGeocentricGreenwichHourAngle(jd, deltaT float64) float64 {
	gast := sf.GreenwichApparentSiderialTime(jd, deltaT)
	alpha := sf.SunGeocentricRightAscension(jd, deltaT)
	gha := sf.Mf.Mod(gast-alpha, 360.0)
	return gha
}

func (sf *SunFunction) SunGeocentricLocalHourAngle(jd, deltaT, gLon float64) float64 {
	gast := sf.GreenwichApparentSiderialTime(jd, deltaT)
	alpha := sf.SunGeocentricRightAscension(jd, deltaT)
	lhaFK5 := sf.Mf.Mod(gast+gLon-alpha, 360.0)
	return lhaFK5
}

func (sf *SunFunction) SunGeocentricAzimuth(jd, deltaT, gLon, gLat float64) float64 {
	lha := sf.SunGeocentricLocalHourAngle(jd, deltaT, gLon)
	dec := sf.SunGeocentricDeclination(jd, deltaT)
	azm := sf.Mf.Mod(
		sf.Mf.Deg(
			math.Atan2(
				math.Sin(sf.Mf.Rad(lha)),
				math.Cos(sf.Mf.Rad(lha))*math.Sin(sf.Mf.Rad(gLat))-
					math.Tan(sf.Mf.Rad(dec))*math.Cos(sf.Mf.Rad(gLat)),
			),
		)+
			180,
		360,
	)
	return azm
}

func (sf *SunFunction) SunGeocentricAltitude(jd, deltaT, gLon, gLat float64) float64 {
	lha := sf.SunGeocentricLocalHourAngle(jd, deltaT, gLon)
	dec := sf.SunGeocentricDeclination(jd, deltaT)
	alt := sf.Mf.Deg(
		math.Asin(
			math.Sin(sf.Mf.Rad(gLat))*math.Sin(sf.Mf.Rad(dec)) +
				math.Cos(sf.Mf.Rad(gLat))*
					math.Cos(sf.Mf.Rad(dec))*
					math.Cos(sf.Mf.Rad(lha)),
		),
	)
	return alt
}

func (sf *SunFunction) SunGeocentricSemidiameter(jd, deltaT float64) float64 {
	r := sf.EarthRadiusVector(jd, deltaT)
	s0 := 15 + 59.63/60 // 15'59.63" dalam menit
	s := (s0 / r) / 60  // hasil dalam derajat
	return s
}

func (sf *SunFunction) SunEquatorialHorizontalParallax(jd, deltaT float64) float64 {
	er := sf.EarthRadiusVector(jd, deltaT)
	phi := 8.794 / (er * 3600) // hasil dalam derajat
	return phi
}

func (sf *SunFunction) TermU(gLat float64) float64 {
	u := math.Atan(0.99664719 * math.Tan(sf.Mf.Rad(gLat)))
	return u
}

func (sf *SunFunction) TermX(gLat, elev float64) float64 {
	u := sf.TermU(gLat)
	x := math.Cos(u) + (elev/6378140)*math.Cos(sf.Mf.Rad(gLat))
	return x
}

func (sf *SunFunction) TermY(gLat, elev float64) float64 {
	u := sf.TermU(gLat)
	y :=
		0.99664719*math.Sin(u) + (elev/6378140)*math.Sin(sf.Mf.Rad(gLat))
	return y
}

func (sf *SunFunction) TermN(jd, deltaT, gLon, gLat, elev float64) float64 {
	lambda := sf.SunGeocentricLongitude(jd, deltaT, "Appa")
	beta := sf.SunGeocentricLatitude(jd, deltaT)
	theta := sf.LocalApparentSiderialTime(jd, deltaT, gLon)
	x := sf.TermX(gLat, elev)
	phi := sf.SunEquatorialHorizontalParallax(jd, deltaT)
	n :=
		math.Cos(sf.Mf.Rad(lambda))*math.Cos(sf.Mf.Rad(beta)) -
			x*math.Sin(sf.Mf.Rad(phi))*math.Cos(sf.Mf.Rad(theta))
	return n
}

func (sf *SunFunction) ParallaxInTheSunRightAscension(jd, deltaT, gLon, gLat, elev float64) float64 {
	x := sf.TermX(gLat, elev)
	phi := sf.SunEquatorialHorizontalParallax(jd, deltaT)
	ha := sf.SunGeocentricLocalHourAngle(jd, deltaT, gLon)
	dec := sf.SunGeocentricDeclination(jd, deltaT)
	dAlpha := sf.Mf.Deg(
		math.Atan2(
			-x*math.Sin(sf.Mf.Rad(phi))*math.Sin(sf.Mf.Rad(ha)),
			math.Cos(sf.Mf.Rad(dec))-
				x*math.Sin(sf.Mf.Rad(phi))*math.Cos(sf.Mf.Rad(ha)),
		),
	)
	return dAlpha
}

func (sf *SunFunction) ParallaxInTheSunAltitude(jd, deltaT, gLon, gLat, elev float64) float64 {
	h := sf.SunGeocentricAltitude(jd, deltaT, gLon, gLat)
	y := sf.TermY(gLat, elev)
	x := sf.TermX(gLat, elev)
	phi := sf.SunEquatorialHorizontalParallax(jd, deltaT)
	// CATATAN: Dart memakai `math.sin` (bukan `asin` seperti versi Bulan); dipertahankan demi paritas.
	P := sf.Mf.Deg(
		math.Sin(
			math.Sqrt(y*y+x*x) * math.Sin(sf.Mf.Rad(phi)) * math.Cos(sf.Mf.Rad(h)),
		),
	)
	return P
}

func (sf *SunFunction) AtmosphericRefractionFromAirlessAltitude(airlessAltitude, pressure, temperature float64) float64 {
	h := airlessAltitude
	P := pressure
	t := temperature
	return (1.02/
		math.Tan(sf.Mf.Rad(h+10.3/(h+5.11)))*
		P/
		1010*
		283/
		(273+t) +
		0.0019279204034639303) /
		60
}

func (sf *SunFunction) SunTopocentricLongitude(jd, deltaT, gLon, gLat, elev float64) float64 {
	lambda := sf.SunGeocentricLongitude(jd, deltaT, "Appa")
	beta := sf.SunGeocentricLatitude(jd, deltaT)
	phi := sf.SunEquatorialHorizontalParallax(jd, deltaT)
	theta := sf.LocalApparentSiderialTime(jd, deltaT, gLon)
	eps := sf.Nt.TrueObliquityOfEcliptic(jd, deltaT)
	x := sf.TermX(gLat, elev)
	y := sf.TermY(gLat, elev)
	n := sf.TermN(jd, deltaT, gLon, gLat, elev)

	lmbdP := sf.Mf.Mod(
		sf.Mf.Deg(
			math.Atan2(
				(math.Sin(sf.Mf.Rad(lambda))*math.Cos(sf.Mf.Rad(beta))-
					math.Sin(sf.Mf.Rad(phi))*
						(y*math.Sin(sf.Mf.Rad(eps))+
							x*math.Cos(sf.Mf.Rad(eps))*math.Sin(sf.Mf.Rad(theta)))),
				n,
			),
		),
		360,
	)
	return lmbdP
}

func (sf *SunFunction) SunTopocentricLatitude(jd, deltaT, gLon, gLat, elev float64) float64 {
	lmbdP := sf.SunTopocentricLongitude(jd, deltaT, gLon, gLat, elev)
	beta := sf.SunGeocentricLatitude(jd, deltaT)
	phi := sf.SunEquatorialHorizontalParallax(jd, deltaT)
	theta := sf.LocalApparentSiderialTime(jd, deltaT, gLon)
	eps := sf.Nt.TrueObliquityOfEcliptic(jd, deltaT)
	x := sf.TermX(gLat, elev)
	y := sf.TermY(gLat, elev)
	n := sf.TermN(jd, deltaT, gLon, gLat, elev)

	btaP := sf.Mf.Deg(
		math.Atan(
			math.Cos(sf.Mf.Rad(lmbdP)) *
				(math.Sin(sf.Mf.Rad(beta)) -
					math.Sin(sf.Mf.Rad(phi))*
						(y*math.Cos(sf.Mf.Rad(eps))-
							x*math.Sin(sf.Mf.Rad(eps))*math.Sin(sf.Mf.Rad(theta)))) /
				n,
		),
	)
	return btaP
}

func (sf *SunFunction) SunTopocentricRightAscension(jd, deltaT, gLon, gLat, elev float64) float64 {
	alpha := sf.SunGeocentricRightAscension(jd, deltaT)
	dAlpha := sf.ParallaxInTheSunRightAscension(
		jd,
		deltaT,
		gLon,
		gLat,
		elev,
	)
	alphP := alpha + dAlpha
	return alphP
}

func (sf *SunFunction) SunTopocentricDeclination(jd, deltaT, gLon, gLat, elev float64) float64 {
	dec := sf.SunGeocentricDeclination(jd, deltaT)
	y := sf.TermY(gLat, elev)
	x := sf.TermX(gLat, elev)
	phi := sf.SunEquatorialHorizontalParallax(jd, deltaT)
	dAlph := sf.ParallaxInTheSunRightAscension(jd, deltaT, gLon, gLat, elev)
	ha := sf.SunGeocentricLocalHourAngle(jd, deltaT, gLon)

	dltP := sf.Mf.Deg(
		math.Atan2(
			(math.Sin(sf.Mf.Rad(dec))-y*math.Sin(sf.Mf.Rad(phi)))*
				math.Cos(sf.Mf.Rad(dAlph)),
			math.Cos(sf.Mf.Rad(dec))-
				x*math.Sin(sf.Mf.Rad(phi))*math.Cos(sf.Mf.Rad(ha)),
		),
	)

	return dltP
}

func (sf *SunFunction) SunTopocentricGreenwichHourAngle(jd, deltaT, gLon, gLat, elev float64) float64 {
	gast := sf.GreenwichApparentSiderialTime(jd, deltaT)
	alpha := sf.SunTopocentricRightAscension(jd, deltaT, gLon, gLat, elev)
	gha := sf.Mf.Mod(gast-alpha, 360.0)
	return gha
}

func (sf *SunFunction) SunTopocentricLocalHourAngel(jd, deltaT, gLon, gLat, elev float64) float64 {
	lha := sf.SunGeocentricLocalHourAngle(jd, deltaT, gLon)
	dAlph := sf.ParallaxInTheSunRightAscension(jd, deltaT, gLon, gLat, elev)
	lhaP := lha - dAlph
	return lhaP
}

func (sf *SunFunction) SunTopocentricAzimuth(jd, deltaT, gLon, gLat, elev float64) float64 {
	lhaP := sf.SunTopocentricLocalHourAngel(jd, deltaT, gLon, gLat, elev)
	dltP := sf.SunTopocentricDeclination(jd, deltaT, gLon, gLat, elev)

	azmP := sf.Mf.Mod(
		sf.Mf.Deg(
			math.Atan2(
				math.Sin(sf.Mf.Rad(lhaP)),
				math.Cos(sf.Mf.Rad(lhaP))*math.Sin(sf.Mf.Rad(gLat))-
					math.Tan(sf.Mf.Rad(dltP))*math.Cos(sf.Mf.Rad(gLat)),
			),
		)+
			180,
		360,
	)

	return azmP
}

func (sf *SunFunction) SunTopocentricAltitude(jd, deltaT, gLon, gLat, elev, pres, temp float64, opt string) float64 {
	dec := sf.SunTopocentricDeclination(jd, deltaT, gLon, gLat, elev)
	lha := sf.SunTopocentricLocalHourAngel(jd, deltaT, gLon, gLat, elev)
	dip := 1.75 / 60 * math.Sqrt(elev)
	sdm := sf.SunTopocentricSemidiameter(jd, deltaT, gLon, gLat, elev)

	//let h = this.sunGeocentricAltitude(jd, deltaT, gLon, gLat);

	//Airless Altitude
	htc := sf.Mf.Deg(
		math.Asin(
			math.Sin(sf.Mf.Rad(gLat))*math.Sin(sf.Mf.Rad(dec)) +
				math.Cos(sf.Mf.Rad(gLat))*
					math.Cos(sf.Mf.Rad(dec))*
					math.Cos(sf.Mf.Rad(lha)),
		),
	) //center

	htu := htc + sdm //upper
	htl := htc - sdm //Lower

	//Refraksi Upper,Center dan Lower
	rhtu := sf.AtmosphericRefractionFromAirlessAltitude(htu, pres, temp)
	rhtc := sf.AtmosphericRefractionFromAirlessAltitude(htc, pres, temp)
	rhtl := sf.AtmosphericRefractionFromAirlessAltitude(htl, pres, temp)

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

func (sf *SunFunction) SunTopocentricSemidiameter(jd, deltaT, gLon, gLat, elev float64) float64 {
	lmbdP := sf.SunTopocentricLongitude(jd, deltaT, gLon, gLat, elev)
	betaP := sf.SunTopocentricLatitude(jd, deltaT, gLon, gLat, elev)
	s := sf.SunGeocentricSemidiameter(jd, deltaT)
	n := sf.TermN(jd, deltaT, gLon, gLat, elev)

	sP := sf.Mf.Deg(
		math.Asin(
			math.Cos(sf.Mf.Rad(lmbdP)) *
				math.Cos(sf.Mf.Rad(betaP)) *
				math.Sin(sf.Mf.Rad(s)) /
				n,
		),
	)

	return sP
}

func (sf *SunFunction) EquationOfTime(jd, deltaT float64) float64 {
	jde := jd + deltaT/86400
	t := sf.JulianDay.Jc(jde)
	tau := sf.JulianDay.Jm(t)

	alpha := sf.SunGeocentricRightAscension(jd, deltaT)
	dPsi := sf.Nt.NutationInLongitude(jd, deltaT)
	epsln := sf.Nt.TrueObliquityOfEcliptic(jd, deltaT)

	lo := sf.Mf.Mod(
		280.4664567+
			360007.6982779*tau+
			0.03032028*math.Pow(tau, 2.0)+
			math.Pow(tau, 3.0)/49931-
			math.Pow(tau, 4.0)/15300-
			math.Pow(tau, 5.0)/2000000,
		360,
	)

	e := lo - 0.0057183 - alpha + dPsi*math.Cos(sf.Mf.Rad(epsln))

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

func (sf *SunFunction) JdGhurubSyams(jdNM, gLat, gLon, gAlt, tmZn float64) float64 {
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
		jdEGS = jdGS + sf.Dt.DeltaT(jdGS)/86400.0

		dltS = sf.SunGeocentricDeclination(jdEGS, 0)
		sdS = sf.SunGeocentricSemidiameter(jdEGS, 0)
		eot = sf.EquationOfTime(jdEGS, 0)

		rfS = 34.16 / 60.0
		dip = 2.1 * math.Sqrt(gAlt) / 60.0
		altTS = -(sdS + rfS + dip - 0.0024)

		coshaS =
			(math.Sin(sf.Mf.Rad(altTS)) -
				math.Sin(sf.Mf.Rad(gLat))*math.Sin(sf.Mf.Rad(dltS))) /
				(math.Cos(sf.Mf.Rad(gLat)) * math.Cos(sf.Mf.Rad(dltS)))

		if math.Abs(coshaS) < 1 {
			haS = sf.Mf.Deg(math.Acos(coshaS))
			kwd = gLon/15.0 - tmZn
			jSunSet = haS/15.0 + 12.0 - eot - kwd
			jdGS = cjdn - 0.5 + (jSunSet-tmZn)/24.0
		} else {
			jdGS = 0.0
		}
	}

	return jdGS
}

func (sf *SunFunction) JdGhurubSyams2(jdNM, gLat, gLon, gAlt, tmZn float64) float64 {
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
	cjdn = math.Floor(jdNM + 0.5 + 0.0/24.0)

	for itr := 1; itr <= 2; itr++ {
		// jdGS tetap dalam UT: LCT - tmZn
		jdGS = cjdn - 0.5 + (jSunSet-tmZn)/24.0
		jdEGS = jdGS + sf.Dt.DeltaT(jdGS)/86400.0

		dltS = sf.SunGeocentricDeclination(jdEGS, 0)
		sdS = sf.SunGeocentricSemidiameter(jdEGS, 0)
		eot = sf.EquationOfTime(jdEGS, 0)

		rfS = 34.16 / 60.0
		dip = 2.1 * math.Sqrt(gAlt) / 60.0
		altTS = -(sdS + rfS + dip - 0.0024)

		coshaS =
			(math.Sin(sf.Mf.Rad(altTS)) -
				math.Sin(sf.Mf.Rad(gLat))*math.Sin(sf.Mf.Rad(dltS))) /
				(math.Cos(sf.Mf.Rad(gLat)) * math.Cos(sf.Mf.Rad(dltS)))

		if math.Abs(coshaS) < 1 {
			haS = sf.Mf.Deg(math.Acos(coshaS))
			kwd = gLon/15.0 - tmZn
			jSunSet = haS/15.0 + 12.0 - eot - kwd
			jdGS = cjdn - 0.5 + (jSunSet-tmZn)/24.0
		} else {
			jdGS = 0.0
		}
	}

	return jdGS
}
