package persistimes

import "math"

// PetaVisibilitasService: port PetaVisibilitasService (persis_times/lib/src/service/peta_visibilitas_service.dart).
// Parameter visibilitas hilal per titik koordinat (Odeh, Yallop, SAAO, Maunder, Bruin, MABIMS, Turki/KHGT).
// Nilai nol siap dipakai (var pv PetaVisibilitasService).
//
// Objek astronomi (bercache) dibuat sekali dan dipakai ulang, sehingga method memakai receiver pointer; satu nilai
// PetaVisibilitasService tidak aman dipakai bersamaan dari beberapa goroutine (buat satu per goroutine).
type PetaVisibilitasService struct {
	mo MoonFunction
	sn SunFunction
	dt DynamicalTime
	mf MathFunction
}

// PetaVisibilitasPreHitungResult: hasil PetaVisibilitasService.PreHitung (Dart: record
// ({double jdIjtimak, double deltaT})).
type PetaVisibilitasPreHitungResult struct {
	JdIjtimak float64 `json:"jdIjtimak"`
	DeltaT    float64 `json:"deltaT"`
}

// PreHitung: pre-hitung JD ijtimak & ΔT — panggil SEKALI sebelum loop peta, lalu teruskan ke Hitung.
func (pv *PetaVisibilitasService) PreHitung(blnH, thnH int) PetaVisibilitasPreHitungResult {
	jd1 := pv.mo.GeocentricConjunction(blnH, thnH, 0.0, "Ijtima")
	dT := pv.dt.DeltaT(math.Floor(jd1) + 0.5)
	jd2 := pv.mo.GeocentricConjunction(blnH, thnH, dT, "Ijtima")
	return PetaVisibilitasPreHitungResult{JdIjtimak: jd2, DeltaT: dT}
}

// Hitung: hitung satu titik koordinat. jdIjtimak & deltaT opsional (nil) — bila salah satunya tidak diisi, keduanya
// dihitung otomatis. Default Dart: jdIjtimak nil, deltaT nil.
func (pv *PetaVisibilitasService) Hitung(blnH, thnH int, gLon, gLat, tmZn float64, tbhHari int,
	jdIjtimak, deltaT *float64) PetaVisibilitasHilalResult {
	mo := &pv.mo
	sn := &pv.sn
	mf := pv.mf

	// Gunakan nilai yang dipass, atau hitung sendiri jika null
	var geojdIjtimak2, dT float64

	if jdIjtimak != nil && deltaT != nil {
		// Pakai nilai yang sudah dihitung di luar → hemat 2 panggilan berat
		geojdIjtimak2 = *jdIjtimak
		dT = *deltaT
	} else {
		// Hitung sendiri (perilaku lama, backward-compatible)
		jd1 := mo.GeocentricConjunction(blnH, thnH, 0.0, "Ijtima")
		dT = pv.dt.DeltaT(math.Floor(jd1) + 0.5)
		geojdIjtimak2 = mo.GeocentricConjunction(blnH, thnH, dT, "Ijtima")
	}

	sunsetJD := sn.JdGhurubSyams(geojdIjtimak2+float64(tbhHari), gLat, gLon, 0.0, tmZn)

	moonGeoAlt := mo.MoonGeocentricAltitude(sunsetJD, dT, gLon, gLat)

	moonTopoAirlessCenter := mo.MoonTopocentricAltitude(sunsetJD, dT, gLon, gLat, 0.0, 1010.0, 10.0, "htc")

	sunTopoAirlessCenter := sn.SunTopocentricAltitude(sunsetJD, dT, gLon, gLat, 0.0, 1010.0, 10.0, "htc")

	moonTopoObsCenter := mo.MoonTopocentricAltitude(sunsetJD, dT, gLon, gLat, 0.0, 1010.0, 10.0, "htoc")

	elongGeo := mo.MoonSunGeocentricElongation(sunsetJD, dT)
	elongTopo := mo.MoonSunTopocentricElongation(sunsetJD, dT, gLon, gLat, 0.0)

	arcv := moonTopoAirlessCenter + math.Abs(sunTopoAirlessCenter)

	sd := mo.MoonTopocentricSemidiameter(sunsetJD, dT, gLon, gLat, 0.0)
	crescentWidthDeg := sd * (1 - math.Cos(mf.Rad(elongTopo)))
	crescentWidthArcmin := crescentWidthDeg * 60

	moonHP := mo.MoonEquatorialHorizontalParallax(sunsetJD, dT)

	moonAz := mo.MoonTopocentricAzimuth(sunsetJD, dT, gLon, gLat, 0.0)
	sunAz := sn.SunTopocentricAzimuth(sunsetJD, dT, gLon, gLat, 0.0)
	// CATATAN: selisih azimut tidak dinormalisasi ke [0, 180] — sama dengan Dart.
	daz := math.Abs(moonAz - sunAz)

	// ── Odeh ──────────────────────────────────────────────────────
	qOdeh := arcv -
		(-0.1018*math.Pow(crescentWidthArcmin, 3) +
			0.7319*math.Pow(crescentWidthArcmin, 2) -
			6.3226*crescentWidthArcmin +
			7.1651)

	// ── Yallop ────────────────────────────────────────────────────
	// CATATAN: W' dihitung dalam satuan derajat (HP dalam derajat), bukan menit busur seperti Yallop asli — sama
	// dengan Dart.
	wPrime := 0.27245 *
		moonHP *
		(1 + math.Sin(mf.Rad(moonGeoAlt))*math.Sin(mf.Rad(moonHP))) *
		(1 - math.Cos(mf.Rad(elongTopo)))

	qYallop := (arcv - (11.8371 - 6.3226*wPrime + 0.7319*math.Pow(wPrime, 2) - 0.1018*math.Pow(wPrime, 3))) /
		10

	// ── SAAO ──────────────────────────────────────────────────────
	dalt1 := 6.36 - 0.0928*daz - 0.0048*math.Pow(daz, 2)
	dalt2 := 8.257 - 0.0928*daz - 0.0048*math.Pow(daz, 2)
	moonLowerLimb := moonTopoAirlessCenter - sd

	var saaoStatus string
	if moonLowerLimb > dalt2 {
		saaoStatus = "Terlihat dengan mata telanjang"
	} else if moonLowerLimb >= dalt1 {
		saaoStatus = "Mungkin terlihat dengan alat optik"
	} else {
		saaoStatus = "Tidak terlihat"
	}

	// ── Maunder ───────────────────────────────────────────────────
	maunderMin := 11 - daz/20 - math.Pow(daz, 2)/100
	maunderVisible := arcv > maunderMin

	// ── Bruin ─────────────────────────────────────────────────────
	bruinMin := 12.4023 -
		9.4878*crescentWidthDeg +
		3.9512*math.Pow(crescentWidthDeg, 2) -
		0.5632*math.Pow(crescentWidthDeg, 3)
	bruinVisible := arcv > bruinMin

	// ── IR MABIMS ─────────────────────────────────────────────────
	mabimsVisible := elongGeo >= 6.4 && moonTopoObsCenter >= 3.0

	// ── Turki/KHGT ────────────────────────────────────────────────
	turkiVisible := elongGeo >= 8.0 && moonGeoAlt >= 5.0

	// ── Zona ──────────────────────────────────────────────────────
	var zonaOdeh string
	if qOdeh >= 5.65 {
		zonaOdeh = "A (Mata telanjang)"
	} else if qOdeh >= 2.0 {
		zonaOdeh = "B (Alat optik, mungkin mata)"
	} else if qOdeh >= -0.96 {
		zonaOdeh = "C (Alat optik saja)"
	} else {
		zonaOdeh = "D (Tidak terlihat)"
	}

	var zonaYallop string
	if qYallop > 0.216 {
		zonaYallop = "A (Mudah dilihat)"
	} else if qYallop > -0.014 {
		zonaYallop = "B (Cuaca cerah)"
	} else if qYallop > -0.16 {
		zonaYallop = "C (Perlu alat optik)"
	} else if qYallop > -0.232 {
		zonaYallop = "D (Perlu alat optik)"
	} else if qYallop > -0.293 {
		zonaYallop = "E (Tidak terlihat)"
	} else {
		zonaYallop = "F (Di bawah limit Danjon)"
	}

	mabimsStatus := "Tidak terlihat (Tidak memenuhi kriteria MABIMS)"
	if mabimsVisible {
		mabimsStatus = "Terlihat (Memenuhi kriteria MABIMS)"
	}
	turkiStatus := "Tidak terlihat (Tidak memenuhi kriteria Turki/KHGT)"
	if turkiVisible {
		turkiStatus = "Terlihat (Memenuhi kriteria Turki/KHGT)"
	}

	return PetaVisibilitasHilalResult{
		GeojdIjtimak:              geojdIjtimak2,
		SunsetJD:                  sunsetJD,
		ElongGeo:                  elongGeo,
		Elongasi:                  elongTopo,
		Arcv:                      arcv,
		Daz:                       daz,
		CrescentWidth:             crescentWidthArcmin,
		MoonAltitude:              moonTopoAirlessCenter,
		MoonTopoAltitudeObsCenter: moonTopoObsCenter,
		MoonGeoAltitude:           moonGeoAlt,
		MoonLowerLimbAltitude:     moonLowerLimb,
		QOdeh:                     qOdeh,
		ZonaOdeh:                  zonaOdeh,
		WPrime:                    wPrime,
		QYallop:                   qYallop,
		ZonaYallop:                zonaYallop,
		Dalt1:                     dalt1,
		Dalt2:                     dalt2,
		SaaoStatus:                saaoStatus,
		MaunderMinimum:            maunderMin,
		MaunderVisible:            maunderVisible,
		BruinMinimum:              bruinMin,
		BruinVisible:              bruinVisible,
		MabimsVisible:             mabimsVisible,
		MabimsStatus:              mabimsStatus,
		TurkiVisible:              turkiVisible,
		TurkiStatus:               turkiStatus,
	}
}
