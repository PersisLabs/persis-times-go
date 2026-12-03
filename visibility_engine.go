package persistimes

import (
	"math"
	"slices"
)

// VisibilityEngine: port extras/visibility-engine.ts (mesin peta visibilitas hilal aplikasi PERSIS TIMES): ghurub,
// rumus kriteria (Odeh, Yallop, Maunder, Bruin, SAAO, IR MABIMS, IR Turki/KHGT), bisection batas zona per baris
// lintang, fajar Selandia Baru, spline & poligon, dan entry point ComputeVisibility.
//
// Objek Matahari/Bulan (SunLike/MoonLike) bercache: satu VisibilityAstro tidak aman dipakai bersamaan dari beberapa
// goroutine. ComputeVisibility/ProcessLatBatch membuat objeknya sendiri.
type visibilityEngine struct{}

// VisibilityEngine: lihat visibilityEngine.
var VisibilityEngine visibilityEngine

var (
	// visibilityEngineOdehThresholds: ambang q Odeh: zona A (≥ 5,65), B (≥ 2,00), C (≥ −0,96).
	visibilityEngineOdehThresholds = [3]float64{5.65, 2.0, -0.96}
	// visibilityEngineYallopThresholds: ambang q Yallop 4 zona: A > 0,216, B > −0,014, C > −0,160, D > −0,232.
	visibilityEngineYallopThresholds = [4]float64{0.216, -0.014, -0.16, -0.232}
	// visibilityEngineAltitudeLines: garis ketinggian hilal (mar'i) yang digambar: 0–5°.
	visibilityEngineAltitudeLines = [6]float64{0.0, 1.0, 2.0, 3.0, 4.0, 5.0}
)

// VisibilityEngineOdehThresholds: ambang q Odeh: zona A (≥ 5,65), B (≥ 2,00), C (≥ −0,96) (Java:
// K_ODEH_THRESHOLDS). Salinan baru setiap pemanggilan.
func VisibilityEngineOdehThresholds() []float64 {
	return slices.Clone(visibilityEngineOdehThresholds[:])
}

// VisibilityEngineYallopThresholds: ambang q Yallop 4 zona: A > 0,216, B > −0,014, C > −0,160, D > −0,232 (zona E/F
// tidak dirender; Java: K_YALLOP_THRESHOLDS). Salinan baru setiap pemanggilan.
func VisibilityEngineYallopThresholds() []float64 {
	return slices.Clone(visibilityEngineYallopThresholds[:])
}

// VisibilityEngineAltitudeLines: garis ketinggian hilal (mar'i) yang digambar: 0–5° (Java: K_ALTITUDE_LINES).
// Salinan baru setiap pemanggilan.
func VisibilityEngineAltitudeLines() []float64 { return slices.Clone(visibilityEngineAltitudeLines[:]) }

const (
	visibilityEngineIrTurki = "IR Turki/KHGT"
	visibilityEngineSedang  = "Akurasi Sedang"
)

// AstroUntukAkurasi: pilih pasangan objek Matahari/Bulan sesuai akurasi (sama dengan aplikasi): "Akurasi Sedang" →
// *SunCalculator/*MoonCalculator (Meeus); lainnya → *SunFunction/*MoonFunction (VSOP87/ELPMPP02). Objek baru setiap
// pemanggilan.
func (visibilityEngine) AstroUntukAkurasi(akurasi string) VisibilityAstro {
	if akurasi == visibilityEngineSedang {
		return VisibilityAstro{Sn: &SunCalculator{}, Mo: &MoonCalculator{}}
	}
	return VisibilityAstro{Sn: &SunFunction{}, Mo: &MoonFunction{}}
}

// ───────────────────────────────────────────────────────────────────
// SUNSET — 2 iterasi Meeus
// ───────────────────────────────────────────────────────────────────

// CalcSunset: ghurub (UT) di (lat, lon) pada tanggal Masehi; nil bila Matahari tidak terbenam.
func (visibilityEngine) CalcSunset(tglM, blnM, thnM int, lat, lon float64, sn SunLike) *SunsetTime {
	var jdc JulianDay
	var dt DynamicalTime
	var mf MathFunction
	jSS := 0.0
	dltT := 0.0
	cosHaS := 0.0
	for range 2 {
		jd := jdc.Kmjd(float64(tglM), float64(blnM), float64(thnM), jSS, 0.0)
		dltT = dt.DeltaT(jd)
		decS := sn.SunGeocentricDeclination(jd, dltT)
		sdS := sn.SunGeocentricSemidiameter(jd, dltT)
		eot := sn.EquationOfTime(jd, dltT)
		altS := -(sdS + 34.16/60.0 - 0.0024)
		cosHaS = (math.Sin(mf.Rad(altS)) - math.Sin(mf.Rad(lat))*math.Sin(mf.Rad(decS))) /
			(math.Cos(mf.Rad(lat)) * math.Cos(mf.Rad(decS)))
		if math.Abs(cosHaS) < 1 {
			jSS = mf.Deg(math.Acos(cosHaS))/15.0 + 12.0 - eot - lon/15.0
		}
	}
	if math.Abs(cosHaS) >= 1 {
		return nil
	}
	return &SunsetTime{JdSunset: jdc.Kmjd(float64(tglM), float64(blnM), float64(thnM), jSS, 0.0), DltT: dltT}
}

// SunsetValues: nilai saat ghurub; nil bila tidak ada ghurub atau ghurub sebelum ijtimak geosentris.
func (v visibilityEngine) SunsetValues(tglM, blnM, thnM int, lat, lon, jdIjtGeo float64, sn SunLike,
	mo MoonLike) *SunsetValues {
	var mf MathFunction
	s := v.CalcSunset(tglM, blnM, thnM, lat, lon, sn)
	if s == nil || s.JdSunset < jdIjtGeo {
		return nil
	}

	jd := s.JdSunset
	dT := s.DltT

	moonAltTopo := mo.MoonTopocentricAltitude(jd, dT, lon, lat, 0.0, 1010.0, 10.0, "htc")
	moonAltMari := mo.MoonTopocentricAltitude(jd, dT, lon, lat, 0.0, 1010.0, 10.0, "htoc")
	sunAltTopo := sn.SunTopocentricAltitude(jd, dT, lon, lat, 0.0, 1010.0, 10.0, "htc")

	moonAltGeo := mo.MoonGeocentricAltitude(jd, dT, lon, lat)
	sunAltGeo := sn.SunGeocentricAltitude(jd, dT, lon, lat)

	arcv := moonAltTopo + math.Abs(sunAltTopo)
	arcvGeo := moonAltGeo - sunAltGeo

	moonAz := mo.MoonTopocentricAzimuth(jd, dT, lon, lat, 0.0)
	sunAz := sn.SunTopocentricAzimuth(jd, dT, lon, lat, 0.0)
	daz := math.Abs(moonAz - sunAz)

	eloGeo := mo.MoonSunGeocentricElongation(jd, dT)

	eT := mo.MoonSunTopocentricElongation(jd, dT, lon, lat, 0.0)
	sd := mo.MoonTopocentricSemidiameter(jd, dT, lon, lat, 0.0)
	w := sd * (1.0 - math.Cos(mf.Rad(eT))) * 60.0
	wYallop := sd * (1.0 - math.Cos(mf.Rad(eloGeo))) * 60.0

	return &SunsetValues{MoonAltTopo: moonAltTopo, MoonAltMari: moonAltMari, MoonAltGeo: moonAltGeo,
		SunAltTopo: sunAltTopo, Arcv: arcv, ArcvGeo: arcvGeo, Daz: daz, EloGeo: eloGeo, W: w, WYallop: wYallop}
}

// ───────────────────────────────────────────────────────────────────
// RUMUS KRITERIA (fungsi murni)
// ───────────────────────────────────────────────────────────────────

// QOdeh: Odeh (2004): q = ARCV − (−0,1018 W³ + 0,7319 W² − 6,3226 W + 7,1651).
func (visibilityEngine) QOdeh(arcv, w float64) float64 {
	return arcv - (-0.1018*math.Pow(w, 3) + 0.7319*math.Pow(w, 2) - 6.3226*w + 7.1651)
}

// QYallop: Yallop (1997): q = (ARCV − (11,8371 − 6,3226 W' + 0,7319 W'² − 0,1018 W'³)) / 10.
func (visibilityEngine) QYallop(arcvGeo, wYallop float64) float64 {
	return (arcvGeo - (11.8371 - 6.3226*wYallop + 0.7319*math.Pow(wYallop, 2) -
		0.1018*math.Pow(wYallop, 3))) / 10.0
}

// Maunder: ARCV − (11 − DAZ/9 − DAZ²/100). Positif = memenuhi.
func (visibilityEngine) Maunder(arcv, daz float64) float64 {
	return arcv - (11.0 - daz/9.0 - (daz*daz)/100.0)
}

// Bruin: ARCV − (12,4023 − 9,4878 W + 3,9512 W² − 0,5632 W³). Positif = memenuhi.
func (visibilityEngine) Bruin(arcv, w float64) float64 {
	return arcv - (12.4023 - 9.4878*w + 3.9512*math.Pow(w, 2) - 0.5632*math.Pow(w, 3))
}

// Saao: SAAO: v1 = alat optik, v2 = mata telanjang. Positif = memenuhi.
func (visibilityEngine) Saao(moonAltTopo, daz float64) SaaoResult {
	return SaaoResult{
		V1: moonAltTopo - (6.36 - 0.0928*daz - 0.0048*daz*daz),
		V2: moonAltTopo - (8.257 - 0.0928*daz - 0.0048*daz*daz),
	}
}

// KriteriaMabims: IR MABIMS (AND): min(tinggi mar'i − 3°, elongasi geosentris − 6,4°). ≥ 0 = memenuhi.
func (visibilityEngine) KriteriaMabims(moonAltMari, eloGeo float64) float64 {
	return math.Min(moonAltMari-3.0, eloGeo-6.4)
}

// KriteriaTurki: IR Turki/KHGT (AND): min(tinggi geosentris − 5°, elongasi geosentris − 8°). ≥ 0 = memenuhi.
func (visibilityEngine) KriteriaTurki(moonAltGeo, eloGeo float64) float64 {
	return math.Min(moonAltGeo-5.0, eloGeo-8.0)
}

// ───────────────────────────────────────────────────────────────────
// BISECTION
// ───────────────────────────────────────────────────────────────────

// Bisect: bisection generik sepanjang bujur [−180, 180]. fVal = −∞ berarti tidak valid (belum ijtimak / tidak ada
// ghurub) → dianggap TIDAK visibel. Hasil: 180 = seluruh baris visibel; nil = tidak ada; selain itu = bujur batas
// (visibel di sisi barat). Default Dart: iters 12.
func (visibilityEngine) Bisect(fVal func(lon float64) float64, threshold float64, iters int) *float64 {
	vis := func(lon float64) bool {
		v := fVal(lon)
		return !math.IsInf(v, -1) && v >= threshold
	}

	west := vis(-180.0)
	east := vis(180.0)

	if west && east {
		return Ptr(180.0)
	}
	if !west && !east {
		return nil
	}

	lonVis, lonInv := 180.0, -180.0
	if west {
		lonVis, lonInv = -180.0, 180.0
	}
	for range iters {
		m := (lonVis + lonInv) / 2.0
		if vis(m) {
			lonVis = m
		} else {
			lonInv = m
		}
	}
	r := (lonVis + lonInv) / 2.0
	if r < -180.0 || r > 180.0 {
		return nil
	}
	return Ptr(r)
}

func (v visibilityEngine) moonAltMariAt(tglM, blnM, thnM int, lat float64, sn SunLike,
	mo MoonLike) func(lon float64) *float64 {
	return func(lon float64) *float64 {
		s := v.CalcSunset(tglM, blnM, thnM, lat, lon, sn)
		if s == nil {
			return nil
		}
		return Ptr(mo.MoonTopocentricAltitude(s.JdSunset, s.DltT, lon, lat, 0.0, 1010.0, 10.0, "htoc"))
	}
}

func visibilityEngineLonOrNil(lonM float64) *float64 {
	if lonM < -180.0 || lonM > 180.0 {
		return nil
	}
	return Ptr(lonM)
}

// BisectMoonAlt0: bisection kurva merah 1: bujur tempat tinggi mar'i Bulan (htoc) = 0.
func (v visibilityEngine) BisectMoonAlt0(tglM, blnM, thnM int, lat float64, sn SunLike, mo MoonLike) *float64 {
	altAt := v.moonAltMariAt(tglM, blnM, thnM, lat, sn, mo)

	aW := altAt(-180.0)
	aE := altAt(180.0)
	if aW == nil {
		return nil
	}
	if *aW < 0.0 {
		return Ptr(-180.0)
	}
	if aE != nil && *aE >= 0.0 {
		return nil
	}
	lonA := -180.0
	lonB := 180.0
	lonM := 0.0
	alt := altAt(0.0)
	for i := 0; i <= 10; i++ {
		if alt == nil {
			return nil
		}
		if *alt >= 0.0 {
			lonA = lonM
		} else {
			lonB = lonM
		}
		lonM = (lonA + lonB) / 2.0
		alt = altAt(lonM)
	}
	return visibilityEngineLonOrNil(lonM)
}

// BisectIjtimakTopo: bisection kurva merah 2: bujur tempat ijtimak toposentris = ghurub.
func (v visibilityEngine) BisectIjtimakTopo(tglM, blnM, thnM int, lat float64, blnH, thnH int, sn SunLike,
	mo MoonLike) *float64 {
	negInf := math.Inf(-1)
	fAt := func(lon float64) float64 {
		s := v.CalcSunset(tglM, blnM, thnM, lat, lon, sn)
		if s == nil {
			return negInf
		}
		return s.JdSunset - mo.TopocentricConjunction(blnH, thnH, s.DltT, lon, lat, 0.0, "Ijtima")
	}

	fW := fAt(-180.0)
	fE := fAt(180.0)
	if fW == negInf {
		return nil
	}
	if fW < 0.0 {
		return Ptr(-180.0)
	}
	if fE != negInf && fE >= 0.0 {
		return nil
	}
	lonA := -180.0
	lonB := 180.0
	lonM := 0.0
	fM := fAt(0.0)
	for i := 0; i <= 10; i++ {
		if fM == negInf {
			return nil
		}
		if fM >= 0.0 {
			lonA = lonM
		} else {
			lonB = lonM
		}
		lonM = (lonA + lonB) / 2.0
		fM = fAt(lonM)
	}
	return visibilityEngineLonOrNil(lonM)
}

// BisectAltLine: bisection garis ketinggian: bujur tempat tinggi mar'i Bulan (htoc) = altDeg.
func (v visibilityEngine) BisectAltLine(tglM, blnM, thnM int, lat, altDeg float64, sn SunLike,
	mo MoonLike) *float64 {
	altAt := v.moonAltMariAt(tglM, blnM, thnM, lat, sn, mo)

	aW := altAt(-180.0)
	aE := altAt(180.0)
	if aW == nil {
		return nil
	}
	if *aW >= altDeg && (aE == nil || *aE >= altDeg) {
		return Ptr(-180.0)
	}
	if *aW < altDeg && (aE == nil || *aE < altDeg) {
		return nil
	}
	lonA, lonB := 180.0, -180.0
	if *aW >= altDeg {
		lonA, lonB = -180.0, 180.0
	}
	lonM := (lonA + lonB) / 2.0
	altM := altAt(lonM)
	for i := 0; i <= 12; i++ {
		if altM == nil {
			return nil
		}
		if *altM >= altDeg {
			lonA = lonM
		} else {
			lonB = lonM
		}
		lonM = (lonA + lonB) / 2.0
		altM = altAt(lonM)
	}
	return visibilityEngineLonOrNil(lonM)
}

// Ghurub00UTCode: kode ghurub terhadap 00:00 UT: 0 = tidak ada ghurub, 1 = jam ghurub UT < 24, 2 = ≥ 24.
func (visibilityEngine) Ghurub00UTCode(tglM, blnM, thnM int, lat, lon float64, sn SunLike) int {
	var jdc JulianDay
	var dt DynamicalTime
	var mf MathFunction
	jSS := 0.0
	cosHaS := 0.0
	for range 2 {
		jd := jdc.Kmjd(float64(tglM), float64(blnM), float64(thnM), jSS, 0.0)
		dltT := dt.DeltaT(jd)
		decS := sn.SunGeocentricDeclination(jd, dltT)
		sdS := sn.SunGeocentricSemidiameter(jd, dltT)
		eot := sn.EquationOfTime(jd, dltT)
		altS := -(sdS + 34.16/60.0 - 0.0024)
		cosHaS = (math.Sin(mf.Rad(altS)) - math.Sin(mf.Rad(lat))*math.Sin(mf.Rad(decS))) /
			(math.Cos(mf.Rad(lat)) * math.Cos(mf.Rad(decS)))
		if math.Abs(cosHaS) < 1 {
			jSS = mf.Deg(math.Acos(cosHaS))/15.0 + 12.0 - eot - lon/15.0
		}
	}
	if math.Abs(cosHaS) >= 1 {
		return 0
	}
	if jSS < 24.0 {
		return 1
	}
	return 2
}

// BisectSunset00UT: bisection garis ghurub = 00:00 UT (Ghurub00UT).
func (v visibilityEngine) BisectSunset00UT(tglM, blnM, thnM int, lat float64, sn SunLike) *float64 {
	lonA := 185.0
	lonB := -185.0
	lonM := (lonA + lonB) / 2.0
	code := v.Ghurub00UTCode(tglM, blnM, thnM, lat, lonM, sn)

	for i := 0; i <= 10; i++ {
		switch code {
		case 1:
			lonA = lonM
			lonM = (lonA + lonB) / 2.0
			code = v.Ghurub00UTCode(tglM, blnM, thnM, lat, lonM, sn)
		case 2:
			lonB = lonM
			lonM = (lonA + lonB) / 2.0
			code = v.Ghurub00UTCode(tglM, blnM, thnM, lat, lonM, sn)
		default:
			return nil
		}
	}
	return visibilityEngineLonOrNil(lonM)
}

// ───────────────────────────────────────────────────────────────────
// PER BARIS LINTANG
// ───────────────────────────────────────────────────────────────────

// ProcessLatBatch: hitung semua batas (zona, kurva merah, garis ketinggian, ghurub 00 UT) untuk daftar lintang.
func (v visibilityEngine) ProcessLatBatch(args LatBatchArgs) []LatRowResult {
	tglM := args.TglM
	blnM := args.BlnM
	thnM := args.ThnM
	blnH := args.BlnH
	thnH := args.ThnH
	method := args.Method
	jdIjtGeo := args.JdIjtimakGeo
	akurasi := visibilityEngineSedang
	if args.Akurasi != nil {
		akurasi = *args.Akurasi
	}
	astro := v.AstroUntukAkurasi(akurasi)
	sn := astro.Sn
	mo := astro.Mo
	negInf := math.Inf(-1)

	out := []LatRowResult{}
	for _, lat := range args.LatList {
		// Kriteria: −∞ bila tidak ada ghurub / belum ijtimak
		sv := func(k func(SunsetValues) float64) func(float64) float64 {
			return func(lon float64) float64 {
				val := v.SunsetValues(tglM, blnM, thnM, lat, lon, jdIjtGeo, sn, mo)
				if val == nil {
					return negInf
				}
				return k(*val)
			}
		}

		// Kurva merah (semua metode)
		lonMA0 := v.BisectMoonAlt0(tglM, blnM, thnM, lat, sn, mo)
		lonIjtT := v.BisectIjtimakTopo(tglM, blnM, thnM, lat, blnH, thnH, sn, mo)
		var lonMerah *float64
		if lonMA0 != nil && lonIjtT != nil {
			if *lonMA0 < *lonIjtT {
				lonMerah = lonMA0
			} else {
				lonMerah = lonIjtT
			}
		} else if lonMA0 != nil {
			lonMerah = lonMA0
		} else {
			lonMerah = lonIjtT
		}

		// Garis ketinggian (semua metode)
		altLines := []*float64{}
		for _, deg := range visibilityEngineAltitudeLines {
			altLines = append(altLines, v.BisectAltLine(tglM, blnM, thnM, lat, deg, sn, mo))
		}

		// Garis ghurub = 00:00 UT — hanya IR Turki/KHGT
		var lonSunset00UT *float64
		if method == visibilityEngineIrTurki {
			lonSunset00UT = v.BisectSunset00UT(tglM, blnM, thnM, lat, sn)
		}

		zones := []*float64{}
		switch method {
		case "Odeh":
			for _, thr := range visibilityEngineOdehThresholds {
				zones = append(zones, v.Bisect(sv(func(x SunsetValues) float64 { return v.QOdeh(x.Arcv, x.W) }), thr, 12))
			}
		case "Yallop":
			for _, thr := range visibilityEngineYallopThresholds {
				zones = append(zones, v.Bisect(sv(func(x SunsetValues) float64 {
					return v.QYallop(x.ArcvGeo, x.WYallop)
				}), thr, 12))
			}
		case "Maunder":
			zones = append(zones, v.Bisect(sv(func(x SunsetValues) float64 { return v.Maunder(x.Arcv, x.Daz) }), 0.0, 12))
		case "SAAO":
			// zona 0 = mata telanjang (DALT2), zona 1 = alat optik (DALT1)
			zones = append(zones, v.Bisect(sv(func(x SunsetValues) float64 {
				return v.Saao(x.MoonAltTopo, x.Daz).V2
			}), 0.0, 12))
			zones = append(zones, v.Bisect(sv(func(x SunsetValues) float64 {
				return v.Saao(x.MoonAltTopo, x.Daz).V1
			}), 0.0, 12))
		case "Bruin":
			zones = append(zones, v.Bisect(sv(func(x SunsetValues) float64 { return v.Bruin(x.Arcv, x.W) }), 0.0, 12))
		case "IR MABIMS":
			zones = append(zones, v.Bisect(sv(func(x SunsetValues) float64 {
				return v.KriteriaMabims(x.MoonAltMari, x.EloGeo)
			}), 0.0, 12))
		case visibilityEngineIrTurki:
			zones = append(zones, v.Bisect(sv(func(x SunsetValues) float64 {
				return v.KriteriaTurki(x.MoonAltGeo, x.EloGeo)
			}), 0.0, 12))
		default:
			zones = append(zones, nil)
		}

		out = append(out, LatRowResult{Lat: lat, Zones: zones, Merah: lonMerah, AltLines: altLines,
			Sunset00UT: lonSunset00UT})
	}
	return out
}

// ───────────────────────────────────────────────────────────────────
// FAJAR SELANDIA BARU (UT)
// ───────────────────────────────────────────────────────────────────

// CalcFajarNZUTC: JD (UT) fajar di Wellington (174°48′ BT, 41°19′ LS, UTC+12) pada hari ijtimak, dengan sudut tinggi
// Matahari hmF (mis. −18). Dipakai KHGT: ijtimak harus sebelum fajar NZ.
func (visibilityEngine) CalcFajarNZUTC(jdIjtGeo, hmF float64, sn SunLike) float64 {
	var mf MathFunction
	lonNZ := 174.0 + 48.0/60.0
	latNZ := -(41.0 + 19.0/60.0)
	tzNZ := 12.0
	kwd := (lonNZ - tzNZ*15.0) / 15.0

	jdMidnight := math.Floor(jdIjtGeo+0.5) - 0.5
	jdfp := jdMidnight + 17/24.0

	dek := sn.SunGeocentricDeclination(jdfp, 0.0)
	eqt := sn.EquationOfTime(jdfp, 0.0)

	cosHAm := (math.Sin(mf.Rad(hmF)) - math.Sin(mf.Rad(latNZ))*math.Sin(mf.Rad(dek))) /
		(math.Cos(mf.Rad(latNZ)) * math.Cos(mf.Rad(dek)))

	ham := mf.Deg(math.Acos(extrasDclamp(cosHAm, -1.0, 1.0)))
	awf := 12.0 - eqt - ham/15.0 - kwd

	awfUTC := dartMod(awf-12.0, 24.0)
	if awfUTC < 0 {
		awfUTC += 24.0
	}

	jdFajar1 := jdMidnight + awfUTC/24.0

	// Iterasi 2
	dek2 := sn.SunGeocentricDeclination(jdFajar1, 0.0)
	eqt2 := sn.EquationOfTime(jdFajar1, 0.0)

	cosHAm2 := (math.Sin(mf.Rad(hmF)) - math.Sin(mf.Rad(latNZ))*math.Sin(mf.Rad(dek2))) /
		(math.Cos(mf.Rad(latNZ)) * math.Cos(mf.Rad(dek2)))
	ham2 := mf.Deg(math.Acos(extrasDclamp(cosHAm2, -1.0, 1.0)))

	awf2 := 12.0 - eqt2 - ham2/15.0 - kwd
	awfUTC2 := dartMod(awf2-12.0, 24.0)
	if awfUTC2 < 0 {
		awfUTC2 += 24.0
	}

	return jdMidnight + awfUTC2/24.0
}

// ───────────────────────────────────────────────────────────────────
// GEOMETRI: spline & poligon
// ───────────────────────────────────────────────────────────────────

// SmoothCatmullRom: spline Catmull-Rom (hasil bujur di-clamp ke [−180, 180]). Titik = []float64{lat, lon}. Kurang
// dari 4 titik → dikembalikan apa adanya (slice yang sama). Default Dart: sub 8.
func (visibilityEngine) SmoothCatmullRom(pts [][]float64, sub int) [][]float64 {
	if len(pts) < 4 {
		return pts
	}
	out := [][]float64{}
	n := len(pts)
	for i := 0; i < n-1; i++ {
		p0 := pts[dartClampInt(i-1, 0, n-1)]
		p1 := pts[i]
		p2 := pts[i+1]
		p3 := pts[dartClampInt(i+2, 0, n-1)]
		for s := range sub {
			t := float64(s) / float64(sub)
			t2 := t * t
			t3 := t2 * t
			lat := 0.5 *
				(2*p1[0] +
					(-p0[0]+p2[0])*t +
					(2*p0[0]-5*p1[0]+4*p2[0]-p3[0])*t2 +
					(-p0[0]+3*p1[0]-3*p2[0]+p3[0])*t3)
			lon := 0.5 *
				(2*p1[1] +
					(-p0[1]+p2[1])*t +
					(2*p0[1]-5*p1[1]+4*p2[1]-p3[1])*t2 +
					(-p0[1]+3*p1[1]-3*p2[1]+p3[1])*t3)
			out = append(out, []float64{lat, extrasDclamp(lon, -180.0, 180.0)})
		}
	}
	out = append(out, pts[n-1])
	return out
}

// BuildPoly: poligon tertutup dari tepi (semua baris lintang). sideLon = −180 (zona kriteria, diisi ke barat) atau
// +180 (zona merah, ke timur). Semua baris menempel di sisi → kosong (zona kosong).
func (v visibilityEngine) BuildPoly(edge [][]float64, sideLon float64) [][]float64 {
	if len(edge) == 0 {
		return [][]float64{}
	}
	semua := true
	for _, e := range edge {
		if !(math.Abs(e[1]-sideLon) < 1e-6) {
			semua = false
			break
		}
	}
	if semua {
		return [][]float64{}
	}
	sr := v.SmoothCatmullRom(edge, 8)
	poly := slices.Clone(sr)
	for i := len(edge) - 1; i >= 0; i-- {
		poly = append(poly, []float64{edge[i][0], sideLon})
	}
	poly = append(poly, poly[0])
	return poly
}

// JumlahZona: jumlah zona per metode (Odeh 3, Yallop 4, SAAO 2, lainnya 1).
func (visibilityEngine) JumlahZona(method string) int {
	switch method {
	case "Odeh":
		return 3
	case "Yallop":
		return 4
	case "SAAO":
		return 2
	default:
		return 1
	}
}

// ───────────────────────────────────────────────────────────────────
// ENTRY POINT
// ───────────────────────────────────────────────────────────────────

// PreHitungIjtimak: JD ijtimak geosentris (2 iterasi ΔT) — sama dengan PetaVisibilitasService.PreHitung.
func (visibilityEngine) PreHitungIjtimak(blnH, thnH int) IjtimakGeo {
	var mo MoonFunction
	var dt DynamicalTime
	jd1 := mo.GeocentricConjunction(blnH, thnH, 0.0, "Ijtima")
	dT := dt.DeltaT(math.Floor(jd1) + 0.5)
	jd2 := mo.GeocentricConjunction(blnH, thnH, dT, "Ijtima")
	return IjtimakGeo{JdIjtimak: jd2, DeltaT: dT}
}

// ComputeVisibility: hitung peta visibilitas hilal global (versi sinkron computeVisibilityIsolate). Berat: dengan
// akurasi selain "Akurasi Sedang" (VSOP87/ELPMPP02) bisa butuh puluhan detik.
func (v visibilityEngine) ComputeVisibility(params VisibilityComputeParams) VisibilityResult {
	var jdc JulianDay
	blnH := params.BlnH
	thnH := params.ThnH
	tbhHari := params.TbhHari
	latStep := 3.0
	if params.LatStep != nil {
		latStep = *params.LatStep
	}
	method := "Odeh"
	if params.Method != nil {
		method = *params.Method
	}
	subuhAngle := -18.0
	if params.SubuhAngle != nil {
		subuhAngle = *params.SubuhAngle
	}
	akurasi := visibilityEngineSedang
	if params.Akurasi != nil {
		akurasi = *params.Akurasi
	}

	jdIjtGeo := v.PreHitungIjtimak(blnH, thnH).JdIjtimak

	jdHitung := jdIjtGeo + float64(tbhHari)
	tglM := atoi(jdc.Jdkm(jdHitung, 0.0, "TGL"))
	blnM := atoi(jdc.Jdkm(jdHitung, 0.0, "BLN"))
	thnM := atoi(jdc.Jdkm(jdHitung, 0.0, "THN"))

	allLats := []float64{}
	for lat := 65.0; lat >= -65.0; lat -= latStep {
		allLats = append(allLats, lat)
	}

	allResults := v.ProcessLatBatch(LatBatchArgs{TglM: tglM, BlnM: blnM, ThnM: thnM, BlnH: blnH, ThnH: thnH,
		JdIjtimakGeo: jdIjtGeo, Method: method, Akurasi: &akurasi, LatList: allLats})
	slices.SortStableFunc(allResults, func(a, b LatRowResult) int {
		d := b.Lat - a.Lat
		switch {
		case d < 0:
			return -1
		case d > 0:
			return 1
		}
		return 0
	})

	nZones := v.JumlahZona(method)

	// Zona kriteria: baris tanpa zona → batas = −180 (kosong)
	polygons := [][][]float64{}
	for zi := range nZones {
		edge := [][]float64{}
		for _, row := range allResults {
			lon := -180.0
			if zi < len(row.Zones) && row.Zones[zi] != nil {
				lon = *row.Zones[zi]
			}
			edge = append(edge, []float64{row.Lat, lon})
		}
		polygons = append(polygons, v.BuildPoly(edge, -180.0))
	}

	// Zona merah (indeks terakhir): baris tanpa merah → batas = +180 (kosong)
	{
		edge := [][]float64{}
		for _, row := range allResults {
			lon := 180.0
			if row.Merah != nil {
				lon = *row.Merah
			}
			edge = append(edge, []float64{row.Lat, lon})
		}
		polygons = append(polygons, v.BuildPoly(edge, 180.0))
	}

	// Garis ketinggian
	altitudeLines := [][][]float64{}
	for ai := range visibilityEngineAltitudeLines {
		pts := [][]float64{}
		for _, row := range allResults {
			if ai < len(row.AltLines) {
				if lon := row.AltLines[ai]; lon != nil && *lon > -180.0 {
					pts = append(pts, []float64{row.Lat, *lon})
				}
			}
		}
		if len(pts) < 2 {
			altitudeLines = append(altitudeLines, [][]float64{})
		} else {
			altitudeLines = append(altitudeLines, v.SmoothCatmullRom(pts, 6))
		}
	}

	sunset00UTLine := [][]float64{}
	var firstVisibleCoord *TitikPeta

	if method == visibilityEngineIrTurki {
		pts := [][]float64{}
		for _, row := range allResults {
			if lon := row.Sunset00UT; lon != nil && *lon >= -180.0 && *lon <= 180.0 {
				pts = append(pts, []float64{row.Lat, *lon})
			}
		}
		if len(pts) >= 2 {
			sunset00UTLine = v.SmoothCatmullRom(pts, 6)
		}

		var maxLon, maxLat *float64
		for _, row := range allResults {
			var lon *float64
			if len(row.Zones) > 0 {
				lon = row.Zones[0]
			}
			if lon != nil && *lon > -180.0 && *lon < 180.0 {
				if maxLon == nil || *lon > *maxLon {
					maxLon = lon
					maxLat = Ptr(row.Lat)
				}
			}
		}
		if maxLon != nil && maxLat != nil {
			firstVisibleCoord = &TitikPeta{Lat: *maxLat, Lon: *maxLon}
		}
	}

	var jdFajarNZ *float64
	var ijtimakSebelumFajarNZ *bool
	if method == visibilityEngineIrTurki {
		var snNZ SunLike = &SunFunction{}
		if akurasi == visibilityEngineSedang {
			snNZ = &SunCalculator{}
		}
		f := v.CalcFajarNZUTC(jdIjtGeo, subuhAngle, snNZ)
		jdFajarNZ = &f
		ijtimakSebelumFajarNZ = Ptr(jdIjtGeo < f)
	}

	return VisibilityResult{
		Polygons:          polygons,
		AltitudeLines:     altitudeLines,
		Sunset00UTLine:    sunset00UTLine,
		FirstVisibleCoord: firstVisibleCoord,
		Info: VisibilityInfo{JdIjtimak: jdIjtGeo, TglM: tglM, BlnM: blnM, ThnM: thnM, JdFajarNZ: jdFajarNZ,
			IjtimakSebelumFajarNZ: ijtimakSebelumFajarNZ},
	}
}
