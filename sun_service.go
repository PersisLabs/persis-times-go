package persistimes

// SunService: port SunService (persis_times/lib/src/service/sun_service.dart): ephemeris Matahari.
//
// Nilai nol siap dipakai. Menyimpan SunFunction bercache, jadi satu nilai tidak aman dipakai bersamaan dari
// beberapa goroutine.
type SunService struct {
	julianDay     JulianDay
	dynamicalTime DynamicalTime
	sunData       SunFunction
}

// Calculate: ephemeris Matahari pada waktu lokal tertentu.
//
// temp = suhu (°C), pres = tekanan udara (mbar), deltaTOverride = ΔT (detik) pengganti; bila nil dihitung dari
// DynamicalTime.DeltaT (default Dart).
func (sv *SunService) Calculate(tglM, blnM, thnM, jam, menit, detik int, gLon, gLat, elev, tmZn, temp, pres float64,
	deltaTOverride *float64) SunResult {
	jamDes := float64(jam) + float64(menit)/60.0 + float64(detik)/3600.0

	jd := sv.julianDay.Kmjd(float64(tglM), float64(blnM), float64(thnM), jamDes, tmZn)
	var dt float64
	if deltaTOverride != nil {
		dt = *deltaTOverride
	} else {
		dt = sv.dynamicalTime.DeltaT(jd)
	}
	s := &sv.sunData

	// Urutan evaluasi mengikuti TS (equationOfTime terakhir); urutan field struct mengikuti interface.
	geoLongitudeTrue := s.SunGeocentricLongitude(jd, dt, "True")
	geoLongitudeApparent := s.SunGeocentricLongitude(jd, dt, "Appa")
	geoLatitudeTrue := s.SunGeocentricLatitude(jd, dt)
	// CATATAN: Dart mengisi lintang apparent dengan nilai yang sama dengan lintang true.
	geoLatitudeApparent := s.SunGeocentricLatitude(jd, dt)
	geoDistanceKm := s.SunGeocentricDistance(jd, dt, "KM")
	geoDistanceAu := s.SunGeocentricDistance(jd, dt, "AU")
	geoDistanceEr := s.SunGeocentricDistance(jd, dt, "ER")
	geoRightAscensionApparent := s.SunGeocentricRightAscension(jd, dt)
	geoDeclinationApparent := s.SunGeocentricDeclination(jd, dt)
	geoGreenwichHourAngleApparent := s.SunGeocentricGreenwichHourAngle(jd, dt)
	geoLocalHourAngleApparent := s.SunGeocentricLocalHourAngle(jd, dt, gLon)
	geoAzimuthApparent := s.SunGeocentricAzimuth(jd, dt, gLon, gLat)
	geoAltitudeApparent := s.SunGeocentricAltitude(jd, dt, gLon, gLat)
	geoHorizontalParallax := s.SunEquatorialHorizontalParallax(jd, dt)
	geoSemidiameter := s.SunGeocentricSemidiameter(jd, dt)

	// ── TOPOSENTRIK ──
	topoLongitudeApparent := s.SunTopocentricLongitude(jd, dt, gLon, gLat, elev)
	topoLatitudeApparent := s.SunTopocentricLatitude(jd, dt, gLon, gLat, elev)
	topoRightAscensionApparent := s.SunTopocentricRightAscension(jd, dt, gLon, gLat, elev)
	topoDeclinationApparent := s.SunTopocentricDeclination(jd, dt, gLon, gLat, elev)
	topoGreenwichHourAngleApparent := s.SunTopocentricGreenwichHourAngle(jd, dt, gLon, gLat, elev)
	topoLocalHourAngleApparent := s.SunTopocentricLocalHourAngel(jd, dt, gLon, gLat, elev)
	topoSemidiameterApparent := s.SunTopocentricSemidiameter(jd, dt, gLon, gLat, elev)
	topoAzimuthApparent := s.SunTopocentricAzimuth(jd, dt, gLon, gLat, elev)

	// Tanpa atmosfer
	topoAltitudeUpperAirless := s.SunTopocentricAltitude(jd, dt, gLon, gLat, elev, pres, temp, "htu")
	topoAltitudeCenterAirless := s.SunTopocentricAltitude(jd, dt, gLon, gLat, elev, pres, temp, "htc")
	topoAltitudeLowerAirless := s.SunTopocentricAltitude(jd, dt, gLon, gLat, elev, pres, temp, "htl")

	// Apparent
	topoAltitudeUpperApparent := s.SunTopocentricAltitude(jd, dt, gLon, gLat, elev, pres, temp, "htau")
	topoAltitudeCenterApparent := s.SunTopocentricAltitude(jd, dt, gLon, gLat, elev, pres, temp, "htac")
	topoAltitudeLowerApparent := s.SunTopocentricAltitude(jd, dt, gLon, gLat, elev, pres, temp, "htal")

	// Observed
	topoAltitudeUpperObserved := s.SunTopocentricAltitude(jd, dt, gLon, gLat, elev, pres, temp, "htou")
	topoAltitudeCenterObserved := s.SunTopocentricAltitude(jd, dt, gLon, gLat, elev, pres, temp, "htoc")
	topoAltitudeLowerObserved := s.SunTopocentricAltitude(jd, dt, gLon, gLat, elev, pres, temp, "htol")

	equationOfTime := s.EquationOfTime(jd, dt)

	return SunResult{
		Jd:                             jd,
		DeltaT:                         dt,
		GeoLongitudeTrue:               geoLongitudeTrue,
		GeoLongitudeApparent:           geoLongitudeApparent,
		GeoLatitudeTrue:                geoLatitudeTrue,
		GeoLatitudeApparent:            geoLatitudeApparent,
		GeoDistanceKm:                  geoDistanceKm,
		GeoDistanceAu:                  geoDistanceAu,
		GeoDistanceEr:                  geoDistanceEr,
		GeoRightAscensionApparent:      geoRightAscensionApparent,
		GeoDeclinationApparent:         geoDeclinationApparent,
		GeoGreenwichHourAngleApparent:  geoGreenwichHourAngleApparent,
		GeoLocalHourAngleApparent:      geoLocalHourAngleApparent,
		GeoAzimuthApparent:             geoAzimuthApparent,
		GeoAltitudeApparent:            geoAltitudeApparent,
		GeoHorizontalParallax:          geoHorizontalParallax,
		GeoSemidiameter:                geoSemidiameter,
		EquationOfTime:                 equationOfTime,
		TopoLongitudeApparent:          topoLongitudeApparent,
		TopoLatitudeApparent:           topoLatitudeApparent,
		TopoRightAscensionApparent:     topoRightAscensionApparent,
		TopoDeclinationApparent:        topoDeclinationApparent,
		TopoGreenwichHourAngleApparent: topoGreenwichHourAngleApparent,
		TopoLocalHourAngleApparent:     topoLocalHourAngleApparent,
		TopoSemidiameterApparent:       topoSemidiameterApparent,
		TopoAzimuthApparent:            topoAzimuthApparent,
		TopoAltitudeUpperAirless:       topoAltitudeUpperAirless,
		TopoAltitudeCenterAirless:      topoAltitudeCenterAirless,
		TopoAltitudeLowerAirless:       topoAltitudeLowerAirless,
		TopoAltitudeUpperApparent:      topoAltitudeUpperApparent,
		TopoAltitudeCenterApparent:     topoAltitudeCenterApparent,
		TopoAltitudeLowerApparent:      topoAltitudeLowerApparent,
		TopoAltitudeUpperObserved:      topoAltitudeUpperObserved,
		TopoAltitudeCenterObserved:     topoAltitudeCenterObserved,
		TopoAltitudeLowerObserved:      topoAltitudeLowerObserved,
	}
}
