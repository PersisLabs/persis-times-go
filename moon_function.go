package persistimes

import "math"

// MoonFunction: port MoonFunction (persis_times/lib/src/core/astronomy/moon_function.dart). Posisi Bulan
// geosentrik/toposentrik, fase, iluminasi, ijtimak, dan terbit/transit/terbenam. Nilai nol siap dipakai.
//
// Field Ml, Mb, Md, dan Sn menyimpan cache 1-slot (seperti Java/Dart), jadi method memakai receiver pointer dan satu
// nilai MoonFunction tidak aman dipakai bersamaan dari beberapa goroutine; buat satu nilai per goroutine.
type MoonFunction struct {
	Ml MoonLongitude
	Mb MoonLatitude
	Md MoonDistance
	Mf MathFunction
	Nt NutationAndObliquity
	Jd JulianDay
	Dt DynamicalTime
	Sn SunFunction
}

// Moon Geocentric Right Ascension
func (mo *MoonFunction) MoonGeocentricRightAscension(jd, deltaT float64) float64 {
	lmbd := mo.Ml.MoonGeocentricLongitude(jd, deltaT, "Appa")
	beta := mo.Mb.MoonGeocentricLatitude(jd, deltaT, "Appa")
	epsln := mo.Nt.TrueObliquityOfEcliptic(jd, deltaT)

	alpha := mo.Mf.Mod(
		mo.Mf.Deg(
			math.Atan2(
				math.Sin(mo.Mf.Rad(lmbd))*math.Cos(mo.Mf.Rad(epsln))-
					math.Tan(mo.Mf.Rad(beta))*math.Sin(mo.Mf.Rad(epsln)),
				math.Cos(mo.Mf.Rad(lmbd)),
			),
		),
		360.0,
	)
	return alpha
}

// Moon Geocentric Declination
func (mo *MoonFunction) MoonGeocentricDeclination(jd, deltaT float64) float64 {
	lmbd := mo.Ml.MoonGeocentricLongitude(jd, deltaT, "Appa")
	beta := mo.Mb.MoonGeocentricLatitude(jd, deltaT, "Appa")
	epsln := mo.Nt.TrueObliquityOfEcliptic(jd, deltaT)

	delta := mo.Mf.Deg(
		math.Asin(
			math.Sin(mo.Mf.Rad(beta))*math.Cos(mo.Mf.Rad(epsln)) +
				math.Cos(mo.Mf.Rad(beta))*
					math.Sin(mo.Mf.Rad(epsln))*
					math.Sin(mo.Mf.Rad(lmbd)),
		),
	)
	return delta
}

func (mo *MoonFunction) MoonGeocentricGreenwichHourAngle(jd, deltaT float64) float64 {
	gast := mo.Sn.GreenwichApparentSiderialTime(jd, deltaT)
	alpha := mo.MoonGeocentricRightAscension(jd, deltaT)
	gha := mo.Mf.Mod(gast-alpha, 360)
	return gha
}

func (mo *MoonFunction) MoonGeocentricLocalHourAngel(jd, deltaT, gLon float64) float64 {
	gast := mo.Sn.GreenwichApparentSiderialTime(jd, deltaT)
	alpha := mo.MoonGeocentricRightAscension(jd, deltaT)
	lhaFK5 := mo.Mf.Mod(gast+gLon-alpha, 360)
	return lhaFK5
}

func (mo *MoonFunction) MoonGeocentricAzimuth(jd, deltaT, gLon, gLat float64) float64 {
	lha := mo.MoonGeocentricLocalHourAngel(jd, deltaT, gLon)
	dec := mo.MoonGeocentricDeclination(jd, deltaT)
	azm := mo.Mf.Mod(
		mo.Mf.Deg(
			math.Atan2(
				math.Sin(mo.Mf.Rad(lha)),
				math.Cos(mo.Mf.Rad(lha))*math.Sin(mo.Mf.Rad(gLat))-
					math.Tan(mo.Mf.Rad(dec))*math.Cos(mo.Mf.Rad(gLat)),
			),
		)+
			180,
		360,
	)
	return azm
}

func (mo *MoonFunction) MoonGeocentricAltitude(jd, deltaT, gLon, gLat float64) float64 {
	lha := mo.MoonGeocentricLocalHourAngel(jd, deltaT, gLon)
	dec := mo.MoonGeocentricDeclination(jd, deltaT)
	alt := mo.Mf.Deg(
		math.Asin(
			math.Sin(mo.Mf.Rad(gLat))*math.Sin(mo.Mf.Rad(dec)) +
				math.Cos(mo.Mf.Rad(gLat))*
					math.Cos(mo.Mf.Rad(dec))*
					math.Cos(mo.Mf.Rad(lha)),
		),
	)
	return alt
}

// Moon Equatorial Horizontal Parallax
func (mo *MoonFunction) MoonEquatorialHorizontalParallax(jd, deltaT float64) float64 {
	distance := mo.Md.MoonGeocentricDistance(jd, deltaT, "KM")
	pi := mo.Mf.Deg(math.Asin(6378.14 / distance))
	return pi
}

func (mo *MoonFunction) MoonGeocentricSemidiameter(jd, deltaT float64) float64 {
	k := 0.272481
	pi := mo.MoonEquatorialHorizontalParallax(jd, deltaT)
	s := mo.Mf.Deg(math.Asin(k * math.Sin(mo.Mf.Rad(pi))))
	return s
}

func (mo *MoonFunction) MoonSunGeocentricElongation(jd, deltaT float64) float64 {
	deltaSun := mo.Sn.SunGeocentricDeclination(jd, deltaT)
	alphaSun := mo.Sn.SunGeocentricRightAscension(jd, deltaT)
	deltaMoon := mo.MoonGeocentricDeclination(jd, deltaT)
	alphaMoon := mo.MoonGeocentricRightAscension(jd, deltaT)

	d := mo.Mf.Deg(
		math.Acos(
			math.Sin(mo.Mf.Rad(deltaSun))*math.Sin(mo.Mf.Rad(deltaMoon)) +
				math.Cos(mo.Mf.Rad(deltaSun))*
					math.Cos(mo.Mf.Rad(deltaMoon))*
					math.Cos(mo.Mf.Rad(alphaSun-alphaMoon)),
		),
	)
	return d
}

func (mo *MoonFunction) MoonGeocentricPhaseAngle(jd, deltaT float64) float64 {
	rSun := mo.Sn.SunGeocentricDistance(jd, deltaT, "KM")
	rMoon := mo.Md.MoonGeocentricDistance(jd, deltaT, "KM")
	d := mo.MoonSunGeocentricElongation(jd, deltaT)
	i := mo.Mf.Deg(
		math.Atan2(
			rSun*math.Sin(mo.Mf.Rad(d)),
			rMoon-rSun*math.Cos(mo.Mf.Rad(d)),
		),
	)
	return i
}

func (mo *MoonFunction) MoonGeocentricDiskIlluminatedFraction(jd, deltaT float64) float64 {
	rSun := mo.Sn.SunGeocentricDistance(jd, deltaT, "KM")
	rMoon := mo.Md.MoonGeocentricDistance(jd, deltaT, "KM")
	d := mo.MoonSunGeocentricElongation(jd, deltaT)
	i := mo.Mf.Deg(
		math.Atan2(
			rSun*math.Sin(mo.Mf.Rad(d)),
			rMoon-rSun*math.Cos(mo.Mf.Rad(d)),
		),
	)
	k := ((1 + math.Cos(mo.Mf.Rad(i))) / 2) * 100
	return k
}

func (mo *MoonFunction) MoonGeocentricBrightLimbAngle(jd, deltaT float64) float64 {
	deltaSun := mo.Sn.SunGeocentricDeclination(jd, deltaT)
	alphaSun := mo.Sn.SunGeocentricRightAscension(jd, deltaT)
	deltaMoon := mo.MoonGeocentricDeclination(jd, deltaT)
	alphaMoon := mo.MoonGeocentricRightAscension(jd, deltaT)

	x := mo.Mf.Mod(
		mo.Mf.Deg(
			math.Atan2(
				math.Cos(mo.Mf.Rad(deltaSun))*math.Sin(mo.Mf.Rad(alphaSun-alphaMoon)),
				math.Sin(mo.Mf.Rad(deltaSun))*math.Cos(mo.Mf.Rad(deltaMoon))-
					math.Cos(mo.Mf.Rad(deltaSun))*
						math.Sin(mo.Mf.Rad(deltaMoon))*
						math.Cos(mo.Mf.Rad(alphaSun-alphaMoon)),
			),
		),
		360,
	)
	return x
}

func (mo *MoonFunction) TermN(jd, deltaT, gLon, gLat, elev float64) float64 {
	lambda := mo.Ml.MoonGeocentricLongitude(jd, deltaT, "Appa")
	beta := mo.Mb.MoonGeocentricLatitude(jd, deltaT, "Appa")
	thta := mo.Sn.LocalApparentSiderialTime(jd, deltaT, gLon)
	x := mo.Sn.TermX(gLat, elev)
	phi := mo.MoonEquatorialHorizontalParallax(jd, deltaT)

	n :=
		math.Cos(mo.Mf.Rad(lambda))*math.Cos(mo.Mf.Rad(beta)) -
			x*math.Sin(mo.Mf.Rad(phi))*math.Cos(mo.Mf.Rad(thta))
	return n
}

func (mo *MoonFunction) ParallaxInTheMoonRightAscension(jd, deltaT, gLon, gLat, elev float64) float64 {
	x := mo.Sn.TermX(gLat, elev)
	phi := mo.MoonEquatorialHorizontalParallax(jd, deltaT)
	ha := mo.MoonGeocentricLocalHourAngel(jd, deltaT, gLon)
	dec := mo.MoonGeocentricDeclination(jd, deltaT)

	dAlpha := mo.Mf.Deg(
		math.Atan2(
			-x*math.Sin(mo.Mf.Rad(phi))*math.Sin(mo.Mf.Rad(ha)),
			math.Cos(mo.Mf.Rad(dec))-
				x*math.Sin(mo.Mf.Rad(phi))*math.Cos(mo.Mf.Rad(ha)),
		),
	)
	return dAlpha
}

func (mo *MoonFunction) AtmosphericRefractionFromApparentAltitude(apparentAltitude, pres, temp float64) float64 {
	h := apparentAltitude
	P := pres
	T := temp

	return (1/
		math.Tan(mo.Mf.Rad(h+7.31/(h+4.4)))*
		P/
		1010*
		283/
		(273+T) +
		0.0013515216737560731) /
		60
}

func (mo *MoonFunction) ParallaxInTheMoonAltitude(jd, deltaT, gLon, gLat, elev float64) float64 {
	h := mo.MoonGeocentricAltitude(jd, deltaT, gLon, gLat)
	y := mo.Sn.TermY(gLat, elev)
	x := mo.Sn.TermX(gLat, elev)
	phi := mo.MoonEquatorialHorizontalParallax(jd, deltaT)

	par := mo.Mf.Deg(
		math.Asin(
			math.Sqrt(y*y+x*x) * math.Sin(mo.Mf.Rad(phi)) * math.Cos(mo.Mf.Rad(h)),
		),
	)
	return par
}

func (mo *MoonFunction) MoonTopocentricLongitude(jd, deltaT, gLon, gLat, elev float64) float64 {
	lmbd := mo.Ml.MoonGeocentricLongitude(jd, deltaT, "Appa")
	beta := mo.Mb.MoonGeocentricLatitude(jd, deltaT, "Appa")
	phi := mo.MoonEquatorialHorizontalParallax(jd, deltaT)
	thta := mo.Sn.LocalApparentSiderialTime(jd, deltaT, gLon)
	eps := mo.Nt.TrueObliquityOfEcliptic(jd, deltaT)
	x := mo.Sn.TermX(gLat, elev)
	y := mo.Sn.TermY(gLat, elev)
	n := mo.TermN(jd, deltaT, gLon, gLat, elev)

	lmbdP := mo.Mf.Mod(
		mo.Mf.Deg(
			math.Atan2(
				(math.Sin(mo.Mf.Rad(lmbd))*math.Cos(mo.Mf.Rad(beta))-
					math.Sin(mo.Mf.Rad(phi))*
						(y*math.Sin(mo.Mf.Rad(eps))+
							x*math.Cos(mo.Mf.Rad(eps))*math.Sin(mo.Mf.Rad(thta)))),
				n,
			),
		),
		360,
	)

	return lmbdP
}

func (mo *MoonFunction) MoonTopocentricLatitude(jd, deltaT, gLon, gLat, elev float64) float64 {
	lmbdP := mo.MoonTopocentricLongitude(jd, deltaT, gLon, gLat, elev)
	beta := mo.Mb.MoonGeocentricLatitude(jd, deltaT, "Appa")
	phi := mo.MoonEquatorialHorizontalParallax(jd, deltaT)
	thta := mo.Sn.LocalApparentSiderialTime(jd, deltaT, gLon)
	eps := mo.Nt.TrueObliquityOfEcliptic(jd, deltaT)
	x := mo.Sn.TermX(gLat, elev)
	y := mo.Sn.TermY(gLat, elev)
	n := mo.TermN(jd, deltaT, gLon, gLat, elev)

	betaP := mo.Mf.Deg(
		math.Atan(
			math.Cos(mo.Mf.Rad(lmbdP)) *
				(math.Sin(mo.Mf.Rad(beta)) -
					math.Sin(mo.Mf.Rad(phi))*
						(y*math.Cos(mo.Mf.Rad(eps))-
							x*math.Sin(mo.Mf.Rad(eps))*math.Sin(mo.Mf.Rad(thta)))) /
				n,
		),
	)

	return betaP
}

func (mo *MoonFunction) MoonTopocentricRightAscension(jd, deltaT, gLon, gLat, elev float64) float64 {
	alpha := mo.MoonGeocentricRightAscension(jd, deltaT)
	dAlph := mo.ParallaxInTheMoonRightAscension(jd, deltaT, gLon, gLat, elev)
	alphP := alpha + dAlph
	return alphP
}

func (mo *MoonFunction) MoonTopocentricDeclination(jd, deltaT, gLon, gLat, elev float64) float64 {
	dec := mo.MoonGeocentricDeclination(jd, deltaT)
	y := mo.Sn.TermY(gLat, elev)
	x := mo.Sn.TermX(gLat, elev)
	phi := mo.MoonEquatorialHorizontalParallax(jd, deltaT)
	dAlph := mo.ParallaxInTheMoonRightAscension(jd, deltaT, gLon, gLat, elev)
	ha := mo.MoonGeocentricLocalHourAngel(jd, deltaT, gLon)

	dltaP := mo.Mf.Deg(
		math.Atan2(
			(math.Sin(mo.Mf.Rad(dec))-y*math.Sin(mo.Mf.Rad(phi)))*
				math.Cos(mo.Mf.Rad(dAlph)),
			math.Cos(mo.Mf.Rad(dec))-
				x*math.Sin(mo.Mf.Rad(phi))*math.Cos(mo.Mf.Rad(ha)),
		),
	)
	return dltaP
}

func (mo *MoonFunction) MoonTopocentricGreenwichHourAngle(jd, deltaT, gLon, gLat, elev float64) float64 {
	gast := mo.Sn.GreenwichApparentSiderialTime(jd, deltaT)
	alph := mo.MoonTopocentricRightAscension(jd, deltaT, gLon, gLat, elev)
	gha := mo.Mf.Mod(gast-alph, 360.0)
	return gha
}

func (mo *MoonFunction) MoonTopocentricLocalHourAngel(jd, deltaT, gLon, gLat, elev float64) float64 {
	lha := mo.MoonGeocentricLocalHourAngel(jd, deltaT, gLon)
	dAlph := mo.ParallaxInTheMoonRightAscension(jd, deltaT, gLon, gLat, elev)
	lhaP := lha - dAlph
	return lhaP
}

func (mo *MoonFunction) MoonTopocentricSemidiameter(jd, deltaT, gLon, gLat, elev float64) float64 {
	lmbdP := mo.MoonTopocentricLongitude(jd, deltaT, gLon, gLat, elev)
	betaP := mo.MoonTopocentricLatitude(jd, deltaT, gLon, gLat, elev)
	s := mo.MoonGeocentricSemidiameter(jd, deltaT)
	n := mo.TermN(jd, deltaT, gLon, gLat, elev)

	sP := mo.Mf.Deg(
		math.Asin(
			math.Cos(mo.Mf.Rad(lmbdP)) *
				math.Cos(mo.Mf.Rad(betaP)) *
				math.Sin(mo.Mf.Rad(s)) /
				n,
		),
	)
	return sP
}

func (mo *MoonFunction) MoonTopocentricAzimuth(jd, deltaT, gLon, gLat, elev float64) float64 {
	lhaP := mo.MoonTopocentricLocalHourAngel(jd, deltaT, gLon, gLat, elev)
	dltP := mo.MoonTopocentricDeclination(jd, deltaT, gLon, gLat, elev)

	azmP := mo.Mf.Mod(
		mo.Mf.Deg(
			math.Atan2(
				math.Sin(mo.Mf.Rad(lhaP)),
				math.Cos(mo.Mf.Rad(lhaP))*math.Sin(mo.Mf.Rad(gLat))-
					math.Tan(mo.Mf.Rad(dltP))*math.Cos(mo.Mf.Rad(gLat)),
			),
		)+
			180,
		360,
	)

	return azmP
}

func (mo *MoonFunction) MoonTopocentricAltitude(jd, deltaT, gLon, gLat, elev, pres, temp float64, opt string) float64 {
	dec := mo.MoonTopocentricDeclination(jd, deltaT, gLon, gLat, elev)
	lHA := mo.MoonTopocentricLocalHourAngel(jd, deltaT, gLon, gLat, elev)

	htc := mo.Mf.Deg(
		math.Asin(
			math.Sin(mo.Mf.Rad(gLat))*math.Sin(mo.Mf.Rad(dec)) +
				math.Cos(mo.Mf.Rad(gLat))*
					math.Cos(mo.Mf.Rad(dec))*
					math.Cos(mo.Mf.Rad(lHA)),
		),
	)

	dip := 1.75 / 60 * math.Sqrt(elev)
	sdc := mo.MoonTopocentricSemidiameter(jd, deltaT, gLon, gLat, elev)

	htu := htc + sdc
	htl := htc - sdc

	rhtu := mo.Sn.AtmosphericRefractionFromAirlessAltitude(htu, pres, temp)
	rhtc := mo.Sn.AtmosphericRefractionFromAirlessAltitude(htc, pres, temp)
	rhtl := mo.Sn.AtmosphericRefractionFromAirlessAltitude(htl, pres, temp)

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

// Keterangan:
// htu  = Airles topocentric altitude of The Moon’s Upper Limb
// htc  = Airless topocentric altitude of The Moon’s Center Limb
// htl  = Airles topocentric altitude of The Moon’s Lower Limb
// htal = Apparent topocentric altitude of The Moon’s Lower Limb
// htac = Apparent topocentric altitude of The Moon’s Center Limb
// htau = Apparent topocentric altitude of The Moon’s Upper Limb
// htou = Observed altitude of The Moon’s Upper Limb
// htoc = Observed altitude of The Moon’s Center Limb
// htol = Observed altitude of The Moon’s Lower Limb

func (mo *MoonFunction) MoonSunTopocentricElongation(jd, deltaT, gLon, gLat, elev float64) float64 {
	dltaS := mo.Sn.SunTopocentricDeclination(
		jd,
		deltaT,
		gLon,
		gLat,
		elev,
	)
	alphS := mo.Sn.SunTopocentricRightAscension(
		jd,
		deltaT,
		gLon,
		gLat,
		elev,
	)
	dltaM := mo.MoonTopocentricDeclination(
		jd,
		deltaT,
		gLon,
		gLat,
		elev,
	)
	alphM := mo.MoonTopocentricRightAscension(
		jd,
		deltaT,
		gLon,
		gLat,
		elev,
	)

	d := mo.Mf.Deg(
		math.Acos(
			math.Sin(mo.Mf.Rad(dltaS))*math.Sin(mo.Mf.Rad(dltaM)) +
				math.Cos(mo.Mf.Rad(dltaS))*
					math.Cos(mo.Mf.Rad(dltaM))*
					math.Cos(mo.Mf.Rad(alphS-alphM)),
		),
	)

	return d
}

func (mo *MoonFunction) MoonTopocentricPhaseAngle(jd, deltaT, gLon, gLat, elev float64) float64 {
	rSn := mo.Sn.SunGeocentricDistance(jd, deltaT, "KM")
	rMn := mo.Md.MoonGeocentricDistance(jd, deltaT, "KM")
	d := mo.MoonSunTopocentricElongation(jd, deltaT, gLon, gLat, elev)

	i := mo.Mf.Deg(
		math.Atan2(rSn*math.Sin(mo.Mf.Rad(d)), rMn-rSn*math.Cos(mo.Mf.Rad(d))),
	)
	return i
}

func (mo *MoonFunction) MoonTopocentricDiskIlluminatedFraction(jd, deltaT, gLon, gLat, elev float64) float64 {
	rSn := mo.Sn.SunGeocentricDistance(jd, deltaT, "KM")
	rMn := mo.Md.MoonGeocentricDistance(jd, deltaT, "KM")
	d := mo.MoonSunTopocentricElongation(jd, deltaT, gLon, gLat, elev)

	i := mo.Mf.Deg(
		math.Atan2(rSn*math.Sin(mo.Mf.Rad(d)), rMn-rSn*math.Cos(mo.Mf.Rad(d))),
	)
	k := ((1 + math.Cos(mo.Mf.Rad(i))) / 2) * 100
	return k
}

func (mo *MoonFunction) MoonTopocentricBrightLimbAngle(jd, deltaT, gLon, gLat, elev float64) float64 {
	dltaSn := mo.Sn.SunTopocentricDeclination(jd, deltaT, gLon, gLat, elev)
	alphSn := mo.Sn.SunTopocentricRightAscension(
		jd,
		deltaT,
		gLon,
		gLat,
		elev,
	)
	dltaMn := mo.MoonTopocentricDeclination(jd, deltaT, gLon, gLat, elev)
	alphMn := mo.MoonTopocentricRightAscension(jd, deltaT, gLon, gLat, elev)

	x := mo.Mf.Mod(
		mo.Mf.Deg(
			math.Atan2(
				math.Cos(mo.Mf.Rad(dltaSn))*math.Sin(mo.Mf.Rad(alphSn-alphMn)),
				math.Sin(mo.Mf.Rad(dltaSn))*math.Cos(mo.Mf.Rad(dltaMn))-
					math.Cos(mo.Mf.Rad(dltaSn))*
						math.Sin(mo.Mf.Rad(dltaMn))*
						math.Cos(mo.Mf.Rad(alphSn-alphMn)),
			),
		),
		360,
	)
	return x
}

func (mo *MoonFunction) MoonPhasesModified(hijriMonth, hijriYear, moonPhaseKind int) float64 {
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

	k = mo.Mf.Floor(k) + kII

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
	m = mo.Mf.Rad(mo.Mf.Mod(m, 360))

	mp :=
		201.5643 +
			385.81693528*k +
			0.0107582*t2 +
			0.00001238*t3 -
			0.000000058*t4
	mp = mo.Mf.Rad(mo.Mf.Mod(mp, 360))

	f :=
		160.7108 +
			390.67050284*k -
			0.0016118*t2 -
			0.00000227*t3 +
			0.000000011*t4
	f = mo.Mf.Rad(mo.Mf.Mod(f, 360))

	om := 124.7746 - 1.56375588*k + 0.0020672*t2 + 0.00000215*t3
	om = mo.Mf.Rad(mo.Mf.Mod(om, 360))

	a1 := mo.Mf.Rad(mo.Mf.Mod(299.77+0.107408*k-0.009173*t*t, 360))
	a2 := mo.Mf.Rad(mo.Mf.Mod(251.88+0.016321*k, 360))
	a3 := mo.Mf.Rad(mo.Mf.Mod(251.83+26.651886*k, 360))
	a4 := mo.Mf.Rad(mo.Mf.Mod(349.42+36.412478*k, 360))
	a5 := mo.Mf.Rad(mo.Mf.Mod(84.66+18.206239*k, 360))
	a6 := mo.Mf.Rad(mo.Mf.Mod(141.74+53.303771*k, 360))
	a7 := mo.Mf.Rad(mo.Mf.Mod(207.14+2.453732*k, 360))
	a8 := mo.Mf.Rad(mo.Mf.Mod(154.84+7.30686*k, 360))
	a9 := mo.Mf.Rad(mo.Mf.Mod(34.52+27.261239*k, 360))
	a10 := mo.Mf.Rad(mo.Mf.Mod(207.19+0.121824*k, 360))
	a11 := mo.Mf.Rad(mo.Mf.Mod(291.34+1.844379*k, 360))
	a12 := mo.Mf.Rad(mo.Mf.Mod(161.72+24.198154*k, 360))
	a13 := mo.Mf.Rad(mo.Mf.Mod(239.56+25.513099*k, 360))
	a14 := mo.Mf.Rad(mo.Mf.Mod(331.55+3.592518*k, 360))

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

func (mo *MoonFunction) JdeEclipseModified(hijriMonth, hijriYear, eclipseKind int) float64 {
	var k float64

	switch eclipseKind {
	case 1:
		k =
			mo.Mf.Floor(
				float64(hijriMonth+12*hijriYear)-17048.5,
			) +
				0.0
	case 2:
		k = math.Floor(float64(hijriMonth+12*hijriYear)-17049.5) + 0.5
	default:
		k = math.Floor(float64(hijriMonth+12*hijriYear)-17048.5) + 0.0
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
	m = mo.Mf.Rad(mo.Mf.Mod(m, 360))

	mp :=
		201.5643 +
			385.81693528*k +
			0.0107582*t2 +
			0.00001238*t3 -
			0.000000058*t4
	mp = mo.Mf.Rad(mo.Mf.Mod(mp, 360))

	f :=
		160.7108 +
			390.67050284*k -
			0.0016118*t2 -
			0.00000227*t3 +
			0.000000011*t4
	f = mo.Mf.Rad(mo.Mf.Mod(f, 360))

	omg := 124.7746 - 1.56375588*k + 0.0020672*t2 + 0.00000215*t3
	omg = mo.Mf.Rad(mo.Mf.Mod(omg, 360))

	if mo.Mf.Abs(math.Sin(f)) > 0.36 {
		return 0.0
	} else {
		f1 := mo.Mf.Deg(f) - 0.02665*math.Sin(omg)
		f1 = mo.Mf.Rad(mo.Mf.Mod(f1, 360))

		a1 := 299.77 + 0.107408*k - 0.009173*t2
		a1 = mo.Mf.Rad(mo.Mf.Mod(a1, 360))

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

func (mo *MoonFunction) GeocentricConjunction(hijriMonth, hijriYear int, deltaT float64, optR string) float64 {
	jdNMGeo := 0.0
	jdNM := mo.MoonPhasesModified(hijriMonth, hijriYear, 1)

	x1 := jdNM - 1.0/24
	x2 := jdNM
	x3 := jdNM + 1.0/24

	y1 :=
		mo.Sn.SunGeocentricLongitude(x1, deltaT, "Appa") -
			mo.Ml.MoonGeocentricLongitude(x1, deltaT, "Appa")
	y2 :=
		mo.Sn.SunGeocentricLongitude(x2, deltaT, "Appa") -
			mo.Ml.MoonGeocentricLongitude(x2, deltaT, "Appa")
	y3 :=
		mo.Sn.SunGeocentricLongitude(x3, deltaT, "Appa") -
			mo.Ml.MoonGeocentricLongitude(x3, deltaT, "Appa")

	a := y2 - y1
	b := y3 - y2
	c := b - a

	n0 := 0.0

	for i := 1; i <= 2; i++ {
		n0 = -2 * y2 / (a + b + c*n0)
		jdNMGeo = jdNM + n0/24
	}

	lonG := mo.Sn.SunGeocentricLongitude(jdNMGeo, deltaT, "Appa")

	switch optR {
	case "Ijtima":
		return jdNMGeo
	case "Bujur":
		return lonG
	default:
		return jdNMGeo
	}
}

func (mo *MoonFunction) TopocentricConjunction(hijriMonth, hijriYear int, deltaT, gLon, gLat, elev float64, optR string) float64 {
	jdNMTopo := 0.0
	jdNM := mo.MoonPhasesModified(hijriMonth, hijriYear, 1)

	x1 := jdNM - 1.0/24
	x2 := jdNM
	x3 := jdNM + 1.0/24

	y1 :=
		mo.Sn.SunTopocentricLongitude(x1, deltaT, gLon, gLat, elev) -
			mo.MoonTopocentricLongitude(x1, deltaT, gLon, gLat, elev)
	y2 :=
		mo.Sn.SunTopocentricLongitude(x2, deltaT, gLon, gLat, elev) -
			mo.MoonTopocentricLongitude(x2, deltaT, gLon, gLat, elev)
	y3 :=
		mo.Sn.SunTopocentricLongitude(x3, deltaT, gLon, gLat, elev) -
			mo.MoonTopocentricLongitude(x3, deltaT, gLon, gLat, elev)

	a := y2 - y1
	b := y3 - y2
	c := b - a

	n0 := 0.0
	// CATATAN: iterasi tambahan di luar loop (total 4×) — sesuai Dart, berbeda dari geocentricConjunction (2×).
	n0 = -2 * y2 / (a + b + c*n0)

	for i := 1; i <= 3; i++ {
		n0 = -2 * y2 / (a + b + c*n0)
		jdNMTopo = jdNM + n0/24
	}

	lonT := mo.Sn.SunTopocentricLongitude(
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

func (mo *MoonFunction) MoonTransitRiseSet(tglM, blnM, thnM int, gLon, gLat, elev, tmZn float64, trsType string, maxItr int) float64 {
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

	jd00UT = mo.Jd.Kmjd(float64(tglM), float64(blnM), float64(thnM), tmZn, tmZn) + -1

	for dItr := 1; dItr <= 3; dItr++ {
		jde00UT = jd00UT + mo.Dt.DeltaT(jd00UT)/86400.0
		alphaMm1d = mo.MoonGeocentricRightAscension(jde00UT-1, 0)
		alphaM00d = mo.MoonGeocentricRightAscension(jde00UT-0, 0)
		alphaMp1d = mo.MoonGeocentricRightAscension(jde00UT+1, 0)

		if trsType == "TRANSIT" {
			deltaM00d = 0
			deltaMm1d = 0
			deltaMp1d = 0
		} else {
			deltaMm1d = mo.MoonGeocentricDeclination(jde00UT-1, 0)
			deltaM00d = mo.MoonGeocentricDeclination(jde00UT-0, 0)
			deltaMp1d = mo.MoonGeocentricDeclination(jde00UT+1, 0)
		}

		pi = mo.MoonEquatorialHorizontalParallax(jde00UT, 0)

		h0 = -(34.0 / 60) + 0.7275*pi - 0.0353*math.Sqrt(elev)
		cosHA0 =
			(math.Sin(mo.Mf.Rad(h0)) -
				math.Sin(mo.Mf.Rad(gLat))*math.Sin(mo.Mf.Rad(deltaM00d))) /
				(math.Cos(mo.Mf.Rad(gLat)) * math.Cos(mo.Mf.Rad(deltaM00d)))

		if math.Abs(cosHA0) <= 1 {
			ha0 = mo.Mf.Deg(math.Acos(cosHA0))
		} else {
			ha0 = 0
		}

		t = (jde00UT - 2451545) / 36525

		theta0 =
			(100.46061837) +
				(36000.770053608 * t) +
				(0.000387933 * t * t) -
				(math.Pow(t, 3.0) / 38710000) +
				(mo.Nt.NutationInLongitude(jde00UT, 0) *
					math.Cos(mo.Mf.Rad(mo.Nt.TrueObliquityOfEcliptic(jde00UT, 0))))

		theta0 = mo.Mf.Mod(theta0, 360)

		m = (alphaM00d - gLon - theta0) / 360

		switch trsType {
		case "TRANSIT":
			// Java/Dart: m = m (tanpa efek).
		case "RISE":
			m = m - ha0/360
		case "SET":
			m = m + ha0/360
		default:
		}

		m = mo.Mf.Mod(m, 1)

		for itr := 1; itr <= maxItr; itr++ {
			sTheta0 = theta0 + 360.985647*m
			sTheta0 = mo.Mf.Mod(sTheta0, 360)
			nT = m
			alphaM = mo.Mf.Mod(
				alphaM00d+
					nT/
						2.0*
						(mo.Mf.Mod((alphaM00d-alphaMm1d), 360)+
							mo.Mf.Mod((alphaMp1d-alphaM00d), 360)+
							nT*
								(mo.Mf.Mod((alphaMp1d-alphaM00d), 360)-
									mo.Mf.Mod((alphaM00d-alphaMm1d), 360))),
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

			if mo.Mf.Mod(ha, 360) > 180 {
				ha = mo.Mf.Mod(ha, 360) - 360
			} else {
				ha = mo.Mf.Mod(ha, 360)
			}

			h = mo.Mf.Deg(
				math.Asin(
					math.Sin(mo.Mf.Rad(gLat))*math.Sin(mo.Mf.Rad(deltaM)) +
						math.Cos(mo.Mf.Rad(gLat))*
							math.Cos(mo.Mf.Rad(deltaM))*
							math.Cos(mo.Mf.Rad(ha)),
				),
			)

			switch trsType {
			case "TRANSIT":
				dltm = -ha / 360
			case "RISE", "SET":
				dltm =
					(h - h0) /
						(360 *
							math.Cos(mo.Mf.Rad(deltaM)) *
							math.Cos(mo.Mf.Rad(gLat)) *
							math.Sin(mo.Mf.Rad(ha)))
			default:
			}

			m = mo.Mf.Mod(m+dltm, 1)
		}

		jdTRS = jd00UT + m
		jd00LT = mo.Jd.Kmjd(float64(tglM), float64(blnM), float64(thnM), 0, tmZn)
		ttrs = parseFloat(mo.Jd.Jdkm(jdTRS, tmZn, "JAMDES"))

		if (jdTRS >= (jd00LT + 0)) && (jdTRS <= (jd00LT + 1)) {
			ttrs = parseFloat(mo.Jd.Jdkm(jdTRS, tmZn, "JAMDES"))
		} else {
			jd00UT = jd00UT + 1
			ttrs = 0
		}
	}
	return ttrs
}
