package persistimes

import "math"

// HisabAwalBulanService: port HisabAwalBulanService (persis_times/lib/src/service/hisab_awal_bulan_service.dart). Data
// Matahari/Bulan (geo & topo) saat ghurub setelah ijtimak, serta parameter & kriteria hilal. Nilai nol siap dipakai;
// setiap panggilan Hitung membuat objek astronomi sendiri (seperti Java/Dart), sehingga aman dipakai bersamaan.
type HisabAwalBulanService struct{}

// Hitung: hisab awal bulan Hijriah blnH/thnH di lokasi pengamat. tbhHari: tambahan hari dari JD ijtimak sebelum
// mencari ghurub. optKriteria tidak dipakai (sama dengan Dart). Identik dengan Dart; lihat HitungDengan.
func (h HisabAwalBulanService) Hitung(blnH, thnH int, gLon, gLat, tmZn, elev, pres, temp float64, tbhHari,
	optKriteria int) HisabAwalBulanResult {
	return h.HitungDengan(blnH, thnH, gLon, gLat, tmZn, elev, pres, temp, tbhHari, optKriteria, false)
}

// HitungDengan: seperti Hitung, dengan opsi koreksi. koreksiTrue true = MoonGeo.LongitudeTrue/LatitudeTrue berisi
// nilai geometris (tanpa nutasi Δψ/aberasi), sesuai Meeus bab 47. false = identik dengan Dart, yang mengisinya dengan
// nilai apparent.
func (HisabAwalBulanService) HitungDengan(blnH, thnH int, gLon, gLat, tmZn, elev, pres, temp float64, tbhHari,
	optKriteria int, koreksiTrue bool) HisabAwalBulanResult {
	// CATATAN: parameter optKriteria tidak dipakai di Dart (kode awalBulanJD dikomentari).
	_ = optKriteria
	var mo MoonFunction
	var ml MoonLongitude
	var mb MoonLatitude
	var md MoonDistance
	var sn SunFunction
	var dt DynamicalTime
	var jd JulianDay
	var mf MathFunction

	geojdIjtimak := mo.GeocentricConjunction(blnH, thnH, 0.0, "Ijtima")

	deltaT := dt.DeltaT(math.Floor(geojdIjtimak) + 0.5)

	geojdIjtimak2 := mo.GeocentricConjunction(blnH, thnH, deltaT, "Ijtima")

	topojdIjtimak := mo.TopocentricConjunction(blnH, thnH, deltaT, gLon, gLat, elev, "Ijtima")

	// CATATAN: ghurub dicari dari ijtimak tanpa ΔT (geojdIjtimak), bukan geojdIjtimak2 — sama dengan Dart.
	sunsetJD := sn.JdGhurubSyams(geojdIjtimak+float64(tbhHari), gLat, gLon, elev, tmZn)

	tglM := atoi(jd.Jdkm(sunsetJD, tmZn, "TglM"))
	blnM := atoi(jd.Jdkm(sunsetJD, tmZn, "BlnM"))
	thnM := atoi(jd.Jdkm(sunsetJD, tmZn, "ThnM"))

	mSet := mo.MoonTransitRiseSet(tglM, blnM, thnM, gLon, gLat, elev, tmZn, "SET", 2)

	var moonsetJD *float64
	if mSet != 0.0 {
		moonsetJD = Ptr(jd.Kmjd(float64(tglM), float64(blnM), float64(thnM), 0.0, 0.0) + (mSet-tmZn)/24.0)
	}

	// Data Matahari Geosentris
	sunGeocentricLongitudeTrue := sn.SunGeocentricLongitude(sunsetJD, deltaT, "True")
	sunGeocentricLongitudeApparent := sn.SunGeocentricLongitude(sunsetJD, deltaT, "Appa")
	sunGeocentricLatitudeTrue := sn.SunGeocentricLatitude(sunsetJD, deltaT)
	sunGeocentricLatitudeApparent := sn.SunGeocentricLatitude(sunsetJD, deltaT)

	sunGeocentricRightAscension := sn.SunGeocentricRightAscension(sunsetJD, deltaT)
	sunGeocentricDeclination := sn.SunGeocentricDeclination(sunsetJD, deltaT)

	sunGeocentricAzimuth := sn.SunGeocentricAzimuth(sunsetJD, deltaT, gLon, gLat)
	sunGeocentricAltitude := sn.SunGeocentricAltitude(sunsetJD, deltaT, gLon, gLat)

	sunGeocentricSemidiameter := sn.SunGeocentricSemidiameter(sunsetJD, deltaT)
	sunEquatorialHorizontalParallax := sn.SunEquatorialHorizontalParallax(sunsetJD, deltaT)

	sunGeocentricDistanceAU := sn.SunGeocentricDistance(sunsetJD, deltaT, "AU")
	sunGeocentricDistanceKM := sn.SunGeocentricDistance(sunsetJD, deltaT, "KM")
	sunGeocentricDistanceER := sn.SunGeocentricDistance(sunsetJD, deltaT, "ER")

	greenwichApparentSiderealTime := sn.GreenwichApparentSiderialTime(sunsetJD, deltaT)

	localApparentSiderealTime := sn.LocalApparentSiderialTime(sunsetJD, deltaT, gLon)

	sunGeocentricGreenwichHourAngle := sn.SunGeocentricGreenwichHourAngle(sunsetJD, deltaT)
	sunGeocentricLocalHourAngle := sn.SunGeocentricLocalHourAngle(sunsetJD, deltaT, gLon)

	// Data Matahari Toposentris
	sunTopocentricLongitudeApparent := sn.SunTopocentricLongitude(sunsetJD, deltaT, gLon, gLat, elev)
	sunTopocentricLatitudeTrue := sn.SunTopocentricLatitude(sunsetJD, deltaT, gLon, gLat, elev)

	sunTopocentricRightAscension := sn.SunTopocentricRightAscension(sunsetJD, deltaT, gLon, gLat, elev)
	sunTopocentricDeclination := sn.SunTopocentricDeclination(sunsetJD, deltaT, gLon, gLat, elev)

	sunTopocentricAzimuth := sn.SunTopocentricAzimuth(sunsetJD, deltaT, gLon, gLat, elev)

	sunTopocentricAltitudeAirlessUpper := sn.SunTopocentricAltitude(sunsetJD, deltaT, gLon, gLat, elev, pres, temp, "htu")
	sunTopocentricAltitudeAirlessCenter := sn.SunTopocentricAltitude(sunsetJD, deltaT, gLon, gLat, elev, pres, temp, "htc")
	sunTopocentricAltitudeAirlessLower := sn.SunTopocentricAltitude(sunsetJD, deltaT, gLon, gLat, elev, pres, temp, "htl")
	sunTopocentricAltitudeApparentsUpper := sn.SunTopocentricAltitude(sunsetJD, deltaT, gLon, gLat, elev, pres, temp, "htau")
	sunTopocentricAltitudeApparentCenter := sn.SunTopocentricAltitude(sunsetJD, deltaT, gLon, gLat, elev, pres, temp, "htac")
	sunTopocentricAltitudeApparentLower := sn.SunTopocentricAltitude(sunsetJD, deltaT, gLon, gLat, elev, pres, temp, "htal")
	sunTopocentricAltitudeObserveredUpper := sn.SunTopocentricAltitude(sunsetJD, deltaT, gLon, gLat, elev, pres, temp, "htou")
	sunTopocentricAltitudeObserveredCenter := sn.SunTopocentricAltitude(sunsetJD, deltaT, gLon, gLat, elev, pres, temp, "htoc")
	sunTopocentricAltitudeObserveredLower := sn.SunTopocentricAltitude(sunsetJD, deltaT, gLon, gLat, elev, pres, temp, "htol")

	sunTopocentricSemidiameter := sn.SunTopocentricSemidiameter(sunsetJD, deltaT, gLon, gLat, elev)

	sunTopocentricGreenwichHourAngle := sn.SunTopocentricGreenwichHourAngle(sunsetJD, deltaT, gLon, gLat, elev)
	sunTopocentricLocalHourAngle := sn.SunTopocentricLocalHourAngel(sunsetJD, deltaT, gLon, gLat, elev)

	// Data Bulan Geosentris
	// CATATAN: opsi "true"/"apparent" (huruf kecil) tidak cocok dengan "True"/"Appa" di MoonLongitude/MoonLatitude,
	// sehingga longitudeTrue & latitudeTrue sebenarnya bernilai apparent (cabang default) — sama dengan Dart.
	// Opsi koreksiTrue memakai "True" agar nilainya geometris.
	optTrue := "true"
	if koreksiTrue {
		optTrue = "True"
	}
	moonGeocentricLongitudeTrue := ml.MoonGeocentricLongitude(sunsetJD, deltaT, optTrue)
	moonGeocentricLongitudeApparent := ml.MoonGeocentricLongitude(sunsetJD, deltaT, "apparent")
	moonGeocentricLatitudeTrue := mb.MoonGeocentricLatitude(sunsetJD, deltaT, optTrue)
	moonGeocentricLatitudeApparent := mb.MoonGeocentricLatitude(sunsetJD, deltaT, "apparent")

	moonGeocentricRightAscension := mo.MoonGeocentricRightAscension(sunsetJD, deltaT)
	moonGeocentricDeclination := mo.MoonGeocentricDeclination(sunsetJD, deltaT)

	moonGeocentricGreenwichHourAngle := mo.MoonGeocentricGreenwichHourAngle(sunsetJD, deltaT)

	moonGeocentricLocalHourAngle := mo.MoonGeocentricLocalHourAngel(sunsetJD, deltaT, gLon)

	moonGeocentricAzimuth := mo.MoonGeocentricAzimuth(sunsetJD, deltaT, gLon, gLat)
	moonGeocentricAltitude := mo.MoonGeocentricAltitude(sunsetJD, deltaT, gLon, gLat)

	moonGeocentricDistanceAU := md.MoonGeocentricDistance(sunsetJD, deltaT, "AU")
	moonGeocentricDistanceKM := md.MoonGeocentricDistance(sunsetJD, deltaT, "KM")
	moonGeocentricDistanceER := md.MoonGeocentricDistance(sunsetJD, deltaT, "ER")

	moonGeocentricSemidiameter := mo.MoonGeocentricSemidiameter(sunsetJD, deltaT)
	moonEquatorialHorizontalParallax := mo.MoonEquatorialHorizontalParallax(sunsetJD, deltaT)

	moonGeocentricPhaseAngle := mo.MoonGeocentricPhaseAngle(sunsetJD, deltaT)
	moonGeocentricDiskIlluminatedFraction := mo.MoonGeocentricDiskIlluminatedFraction(sunsetJD, deltaT)

	moonGeocentricBrightLimbAngle := mo.MoonGeocentricBrightLimbAngle(sunsetJD, deltaT)

	// Data Bulan Toposentris
	moonTopocentricLongitudeApparent := mo.MoonTopocentricLongitude(sunsetJD, deltaT, gLon, gLat, elev)
	moonTopocentricLatitudeApparent := mo.MoonTopocentricLatitude(sunsetJD, deltaT, gLon, gLat, elev)

	moonTopocentricRightAscension := mo.MoonTopocentricRightAscension(sunsetJD, deltaT, gLon, gLat, elev)

	moonTopocentricDeclination := mo.MoonTopocentricDeclination(sunsetJD, deltaT, gLon, gLat, elev)

	moonTopocentricGreenwichHourAngle := mo.MoonTopocentricGreenwichHourAngle(sunsetJD, deltaT, gLon, gLat, elev)

	moonTopocentricLocalHourAngle := mo.MoonTopocentricLocalHourAngel(sunsetJD, deltaT, gLon, gLat, elev)

	moonTopocentricSemidiameter := mo.MoonTopocentricSemidiameter(sunsetJD, deltaT, gLon, gLat, elev)

	moonTopocentricPhaseAngle := mo.MoonTopocentricPhaseAngle(sunsetJD, deltaT, gLon, gLat, elev)
	moonTopocentricDiskIlluminatedFraction := mo.MoonTopocentricDiskIlluminatedFraction(sunsetJD, deltaT, gLon, gLat, elev)
	moonTopocentricBrightLimbAngle := mo.MoonTopocentricBrightLimbAngle(sunsetJD, deltaT, gLon, gLat, elev)

	moonTopocentricAzimuth := mo.MoonTopocentricAzimuth(sunsetJD, deltaT, gLon, gLat, elev)

	moonTopocentricAltitudeAirlessUpper := mo.MoonTopocentricAltitude(sunsetJD, deltaT, gLon, gLat, elev, pres, temp, "htu")
	moonTopocentricAltitudeAirlessCenter := mo.MoonTopocentricAltitude(sunsetJD, deltaT, gLon, gLat, elev, pres, temp, "htc")
	moonTopocentricAltitudeAirlessLower := mo.MoonTopocentricAltitude(sunsetJD, deltaT, gLon, gLat, elev, pres, temp, "htl")
	moonTopocentricAltitudeApparentsUpper := mo.MoonTopocentricAltitude(sunsetJD, deltaT, gLon, gLat, elev, pres, temp, "htau")
	moonTopocentricAltitudeApparentCenter := mo.MoonTopocentricAltitude(sunsetJD, deltaT, gLon, gLat, elev, pres, temp, "htac")
	moonTopocentricAltitudeApparentLower := mo.MoonTopocentricAltitude(sunsetJD, deltaT, gLon, gLat, elev, pres, temp, "htal")
	moonTopocentricAltitudeObserveredUpper := mo.MoonTopocentricAltitude(sunsetJD, deltaT, gLon, gLat, elev, pres, temp, "htou")
	moonTopocentricAltitudeObserveredCenter := mo.MoonTopocentricAltitude(sunsetJD, deltaT, gLon, gLat, elev, pres, temp, "htoc")
	moonTopocentricAltitudeObserveredLower := mo.MoonTopocentricAltitude(sunsetJD, deltaT, gLon, gLat, elev, pres, temp, "htol")

	elongGeo := mo.MoonSunGeocentricElongation(sunsetJD, deltaT)

	elongTopo := mo.MoonSunTopocentricElongation(sunsetJD, deltaT, gLon, gLat, elev)

	relAltGeo := moonGeocentricAltitude + math.Abs(sunGeocentricAltitude)

	relAltTopo := moonTopocentricAltitudeAirlessCenter + math.Abs(sunTopocentricAltitudeAirlessCenter)

	crescentGeo := mo.MoonGeocentricSemidiameter(sunsetJD, deltaT) * (1 - math.Cos(mf.Rad(elongGeo)))

	crescentTopo := mo.MoonTopocentricSemidiameter(sunsetJD, deltaT, gLon, gLat, elev) *
		(1 - math.Cos(mf.Rad(elongTopo)))

	qOdeh := relAltTopo -
		(-0.1018*math.Pow(crescentTopo*60, 3) +
			0.7319*math.Pow(crescentTopo*60, 2) -
			6.3226*(crescentTopo*60) +
			7.1651)

	var bestTime *float64

	if moonsetJD != nil {
		bestTime = Ptr(parseFloat(jd.Jdkm(sunsetJD, tmZn, "JAMDES")) +
			(4.0/9)*((*moonsetJD-sunsetJD)*24.0))
	}

	// ===================
	// KRITERIA
	// ===================

	imkanMabimsStatus := 2.0
	if moonTopocentricAltitudeObserveredCenter >= 3.0 && elongGeo >= 6.4 {
		imkanMabimsStatus = 1.0
	}

	imkanTurkiStatus := 2.0
	if moonGeocentricAltitude >= 5.0 && elongGeo >= 8 {
		imkanTurkiStatus = 1.0
	}

	wujudHilalStatus := 2.0
	if moonTopocentricAltitudeObserveredUpper > 0.0 {
		wujudHilalStatus = 1.0
	}

	sunGeo := SunDataGeo{
		LongitudeTrue:                 sunGeocentricLongitudeTrue,
		LongitudeApparent:             sunGeocentricLongitudeApparent,
		LatitudeTrue:                  sunGeocentricLatitudeTrue,
		LatitudeApparent:              sunGeocentricLatitudeApparent,
		RightAscension:                sunGeocentricRightAscension,
		Declination:                   sunGeocentricDeclination,
		GreenwichApparentSiderealTime: greenwichApparentSiderealTime,
		LocalApparentSiderealTime:     localApparentSiderealTime,
		GreenwichHourAngle:            sunGeocentricGreenwichHourAngle,
		LocalHourAngle:                sunGeocentricLocalHourAngle,
		Azimuth:                       sunGeocentricAzimuth,
		Altitude:                      sunGeocentricAltitude,
		DistanceAU:                    sunGeocentricDistanceAU,
		DistanceKm:                    sunGeocentricDistanceKM,
		DistanceER:                    sunGeocentricDistanceER,
		Semidiameter:                  sunGeocentricSemidiameter,
		HorizontalParallax:            sunEquatorialHorizontalParallax,
	}

	sunTopo := SunDataTopo{
		LongitudeApparent:        sunTopocentricLongitudeApparent,
		LatitudeApparent:         sunTopocentricLatitudeTrue,
		RightAscension:           sunTopocentricRightAscension,
		Declination:              sunTopocentricDeclination,
		Azimuth:                  sunTopocentricAzimuth,
		AltitudeAirlessUpper:     sunTopocentricAltitudeAirlessUpper,
		AltitudeAirlessCenter:    sunTopocentricAltitudeAirlessCenter,
		AltitudeAirlessLower:     sunTopocentricAltitudeAirlessLower,
		AltitudeApparentUpper:    sunTopocentricAltitudeApparentsUpper,
		AltitudeApparentCenter:   sunTopocentricAltitudeApparentCenter,
		AltitudeApparentLower:    sunTopocentricAltitudeApparentLower,
		AltitudeObserveredUpper:  sunTopocentricAltitudeObserveredUpper,
		AltitudeObserveredCenter: sunTopocentricAltitudeObserveredCenter,
		AltitudeObserveredLower:  sunTopocentricAltitudeObserveredLower,
		Semidiameter:             sunTopocentricSemidiameter,
		GreenwichHourAngle:       sunTopocentricGreenwichHourAngle,
		LocalHourAngle:           sunTopocentricLocalHourAngle,
	}

	moonGeo := MoonDataGeo{
		LongitudeTrue:            moonGeocentricLongitudeTrue,
		LongitudeApparent:        moonGeocentricLongitudeApparent,
		LatitudeTrue:             moonGeocentricLatitudeTrue,
		LatitudeApparent:         moonGeocentricLatitudeApparent,
		RightAscension:           moonGeocentricRightAscension,
		Declination:              moonGeocentricDeclination,
		DistanceAU:               moonGeocentricDistanceAU,
		DistanceKm:               moonGeocentricDistanceKM,
		DistanceER:               moonGeocentricDistanceER,
		GreenwichHourAngle:       moonGeocentricGreenwichHourAngle,
		LocalHourAngle:           moonGeocentricLocalHourAngle,
		HorizontalParallax:       moonEquatorialHorizontalParallax,
		Semidiameter:             moonGeocentricSemidiameter,
		Azimuth:                  moonGeocentricAzimuth,
		Altitude:                 moonGeocentricAltitude,
		PhaseAngle:               moonGeocentricPhaseAngle,
		DiskIlluminationFraction: moonGeocentricDiskIlluminatedFraction,
		BrightLimbAngle:          moonGeocentricBrightLimbAngle,
	}

	moonTopo := MoonDataTopo{
		LongitudeApparent:  moonTopocentricLongitudeApparent,
		LatitudeApparent:   moonTopocentricLatitudeApparent,
		RightAscension:     moonTopocentricRightAscension,
		Declination:        moonTopocentricDeclination,
		GreenwichHourAngle: moonTopocentricGreenwichHourAngle,
		LocalHourAngle:     moonTopocentricLocalHourAngle,
		// CATATAN: memakai paralaks horizontal geosentrik — sama dengan Dart.
		HorizontalParallax:       moonEquatorialHorizontalParallax,
		Semidiameter:             moonTopocentricSemidiameter,
		Azimuth:                  moonTopocentricAzimuth,
		AltitudeAirlessUpper:     moonTopocentricAltitudeAirlessUpper,
		AltitudeAirlessCenter:    moonTopocentricAltitudeAirlessCenter,
		AltitudeAirlessLower:     moonTopocentricAltitudeAirlessLower,
		AltitudeApparentUpper:    moonTopocentricAltitudeApparentsUpper,
		AltitudeApparentCenter:   moonTopocentricAltitudeApparentCenter,
		AltitudeApparentLower:    moonTopocentricAltitudeApparentLower,
		AltitudeObservedUpper:    moonTopocentricAltitudeObserveredUpper,
		AltitudeObservedCenter:   moonTopocentricAltitudeObserveredCenter,
		AltitudeObservedLower:    moonTopocentricAltitudeObserveredLower,
		PhaseAngle:               moonTopocentricPhaseAngle,
		DiskIlluminationFraction: moonTopocentricDiskIlluminatedFraction,
		BrightLimbAngle:          moonTopocentricBrightLimbAngle,
	}

	hilal := HilalData{
		ElongationGeo:        elongGeo,
		ElongationTopo:       elongTopo,
		CrescentWidthGeo:     crescentGeo,
		CrescentWidthTopo:    crescentTopo,
		RelativeAltitudeGeo:  relAltGeo,
		RelativeAltitudeTopo: relAltTopo,
		QOdeh:                qOdeh,
		BestTime:             bestTime,
		ImkanMabimsStatus:    imkanMabimsStatus,
		ImkanTurkiStatus:     imkanTurkiStatus,
		WujudHilalStatus:     wujudHilalStatus,
	}

	return HisabAwalBulanResult{
		Jd:                sunsetJD,
		DeltaT:            deltaT,
		GeojdIjtimak:      geojdIjtimak2,
		TopojdIjtimak:     topojdIjtimak,
		SunsetJD:          sunsetJD,
		MoonsetJD:         moonsetJD,
		ImkanMabimsStatus: imkanMabimsStatus,
		ImkanTurkiStatus:  imkanTurkiStatus,
		WujudHilalStatus:  wujudHilalStatus,
		SunGeo:            sunGeo,
		SunTopo:           sunTopo,
		MoonGeo:           moonGeo,
		MoonTopo:          moonTopo,
		Hilal:             hilal,
	}
}
