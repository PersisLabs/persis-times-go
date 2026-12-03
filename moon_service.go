package persistimes

// MoonService: port MoonService (persis_times/lib/src/service/moon_service.dart): ephemeris Bulan.
//
// Nilai nol siap dipakai. Menyimpan class bercache (MoonLongitude, MoonFunction, ...), jadi satu nilai tidak aman
// dipakai bersamaan dari beberapa goroutine.
type MoonService struct {
	julianDay     JulianDay
	dynamicalTime DynamicalTime
	moonLon       MoonLongitude
	moonLat       MoonLatitude
	moonDis       MoonDistance
	moonData      MoonFunction
}

// Calculate: ephemeris Bulan pada waktu lokal tertentu.
//
// temp = suhu (°C), pres = tekanan udara (mbar), deltaTOverride = ΔT (detik) pengganti; bila nil dihitung dari
// DynamicalTime.DeltaT (default Dart).
func (sv *MoonService) Calculate(tglM, blnM, thnM, jam, menit, detik int, gLon, gLat, elev, tmZn, temp, pres float64,
	deltaTOverride *float64) MoonResult {
	jamDes := float64(jam) + float64(menit)/60.0 + float64(detik)/3600.0

	jd := sv.julianDay.Kmjd(float64(tglM), float64(blnM), float64(thnM), jamDes, tmZn)
	var dt float64
	if deltaTOverride != nil {
		dt = *deltaTOverride
	} else {
		dt = sv.dynamicalTime.DeltaT(jd)
	}
	m := &sv.moonData

	moonSet := m.MoonTransitRiseSet(tglM, blnM, thnM, gLon, gLat, elev, tmZn, "SET", 2)
	moonRise := m.MoonTransitRiseSet(tglM, blnM, thnM, gLon, gLat, elev, tmZn, "RISE", 2)
	moonTransit := m.MoonTransitRiseSet(tglM, blnM, thnM, gLon, gLat, elev, tmZn, "TRANSIT", 2)

	jd0 := func() float64 { return sv.julianDay.Kmjd(float64(tglM), float64(blnM), float64(thnM), 0.0, 0.0) }

	var moonRiseJD, moonTransitJD, moonSetJD *float64
	if moonRise != 0.0 {
		moonRiseJD = Ptr(jd0() + (moonRise-tmZn)/24.0)
	}
	if moonTransit != 0.0 {
		moonTransitJD = Ptr(jd0() + (moonTransit-tmZn)/24.0)
	}
	if moonSet != 0.0 {
		moonSetJD = Ptr(jd0() + (moonSet-tmZn)/24.0)
	}

	// Urutan evaluasi literal struct Go kiri-ke-kanan, sama dengan argumen constructor Java.
	return MoonResult{
		Jd:     jd,
		DeltaT: dt,

		// ── GEOSENTRIK ──
		GeoLongitudeTrue:              sv.moonLon.MoonGeocentricLongitude(jd, dt, "True"),
		GeoLongitudeApparent:          sv.moonLon.MoonGeocentricLongitude(jd, dt, "Appa"),
		GeoLatitudeTrue:               sv.moonLat.MoonGeocentricLatitude(jd, dt, "True"),
		GeoLatitudeApparent:           sv.moonLat.MoonGeocentricLatitude(jd, dt, "Appa"),
		GeoDistanceKm:                 sv.moonDis.MoonGeocentricDistance(jd, dt, "KM"),
		GeoDistanceAu:                 sv.moonDis.MoonGeocentricDistance(jd, dt, "AU"),
		GeoDistanceEr:                 sv.moonDis.MoonGeocentricDistance(jd, dt, "ER"),
		GeoRightAscensionApparent:     m.MoonGeocentricRightAscension(jd, dt),
		GeoDeclinationApparent:        m.MoonGeocentricDeclination(jd, dt),
		GeoGreenwichHourAngleApparent: m.MoonGeocentricGreenwichHourAngle(jd, dt),
		GeoLocalHourAngleApparent:     m.MoonGeocentricLocalHourAngel(jd, dt, gLon),
		GeoAzimuthApparent:            m.MoonGeocentricAzimuth(jd, dt, gLon, gLat),
		GeoAltitudeApparent:           m.MoonGeocentricAltitude(jd, dt, gLon, gLat),
		GeoHorizontalParallax:         m.MoonEquatorialHorizontalParallax(jd, dt),
		GeoSemidiameter:               m.MoonGeocentricSemidiameter(jd, dt),
		GeoPhaseAngle:                 m.MoonGeocentricPhaseAngle(jd, dt),
		GeoIlluminatedFraction:        m.MoonGeocentricDiskIlluminatedFraction(jd, dt),
		GeoBrightLimbAngle:            m.MoonGeocentricBrightLimbAngle(jd, dt),
		GeoSunElongation:              m.MoonSunGeocentricElongation(jd, dt),

		// ── TOPOSENTRIK ──
		TopoLongitudeApparent:           m.MoonTopocentricLongitude(jd, dt, gLon, gLat, elev),
		TopoLatitudeApparent:            m.MoonTopocentricLatitude(jd, dt, gLon, gLat, elev),
		TopoRightAscensionApparent:      m.MoonTopocentricRightAscension(jd, dt, gLon, gLat, elev),
		TopoDeclinationApparent:         m.MoonTopocentricDeclination(jd, dt, gLon, gLat, elev),
		TopoGreenwichHourAngleApparent:  m.MoonTopocentricGreenwichHourAngle(jd, dt, gLon, gLat, elev),
		TopoLocalHourAngleApparent:      m.MoonTopocentricLocalHourAngel(jd, dt, gLon, gLat, elev),
		TopoSemidiameterApparent:        m.MoonTopocentricSemidiameter(jd, dt, gLon, gLat, elev),
		TopoPhaseAngleApparent:          m.MoonTopocentricPhaseAngle(jd, dt, gLon, gLat, elev),
		TopoIlluminatedFractionApparent: m.MoonTopocentricDiskIlluminatedFraction(jd, dt, gLon, gLat, elev),
		TopoBrightLimbAngleApparent:     m.MoonTopocentricBrightLimbAngle(jd, dt, gLon, gLat, elev),
		TopoAzimuthApparent:             m.MoonTopocentricAzimuth(jd, dt, gLon, gLat, elev),

		// Tanpa atmosfer
		TopoAltitudeUpperAirless:  m.MoonTopocentricAltitude(jd, dt, gLon, gLat, elev, pres, temp, "htu"),
		TopoAltitudeCenterAirless: m.MoonTopocentricAltitude(jd, dt, gLon, gLat, elev, pres, temp, "htc"),
		TopoAltitudeLowerAirless:  m.MoonTopocentricAltitude(jd, dt, gLon, gLat, elev, pres, temp, "htl"),

		// Apparent
		TopoAltitudeUpperApparent:  m.MoonTopocentricAltitude(jd, dt, gLon, gLat, elev, pres, temp, "htau"),
		TopoAltitudeCenterApparent: m.MoonTopocentricAltitude(jd, dt, gLon, gLat, elev, pres, temp, "htac"),
		TopoAltitudeLowerApparent:  m.MoonTopocentricAltitude(jd, dt, gLon, gLat, elev, pres, temp, "htal"),

		// Observed
		TopoAltitudeUpperObserved:  m.MoonTopocentricAltitude(jd, dt, gLon, gLat, elev, pres, temp, "htou"),
		TopoAltitudeCenterObserved: m.MoonTopocentricAltitude(jd, dt, gLon, gLat, elev, pres, temp, "htoc"),
		TopoAltitudeLowerObserved:  m.MoonTopocentricAltitude(jd, dt, gLon, gLat, elev, pres, temp, "htol"),

		TopoSunElongationApparent: m.MoonSunTopocentricElongation(jd, dt, gLon, gLat, elev),

		JdMoonRise:    moonRiseJD,
		JdMoonTransit: moonTransitJD,
		JdMoonSet:     moonSetJD,
	}
}
