package persistimes

import (
	"math"
	"slices"
	"strconv"
)

// KurvaVisib: port extras/kurva-visib.ts (rumus dari kurva_visib_tab.dart, aplikasi PERSIS TIMES,
// lib/pages/almanak_page/tabs/) — diagram "Kurva Visibilitas" gaya RHI: posisi hilal saat ghurub di beberapa lokasi
// (beda azimut vs tinggi mar'i) beserta kurva kriteria (Odeh, MABIMS, Turki, Danjon, QRNU).
//
// Hanya bagian komputasi; widget/painter tidak diport. Fungsi bantu painter yang murni (FromMari, BatasZonaOdeh,
// DazPadaTinggi) diekspor agar pemakai bisa menggambar kurva sendiri.
type kurvaVisib struct{}

// KurvaVisib: lihat kurvaVisib.
var KurvaVisib kurvaVisib

// Parameter kriteria.
const (
	KurvaVisibMabims238AltMari = 2.0    // MABIMS-238T: tinggi mar'i 2°
	KurvaVisibMabims238Elong   = 3.0    // MABIMS-238T: elongasi toposentris 3°
	KurvaVisibMabims364AltMari = 3.0    // MABIMS-364: tinggi mar'i 3°
	KurvaVisibMabims364Elong   = 6.4    // MABIMS-364: elongasi 6,4° (T / G)
	KurvaVisibIstanbulAlt      = 5.0    // TURKI-58G: tinggi 5° (sumbu tinggi mar'i)
	KurvaVisibIstanbulElong    = 8.0    // TURKI-58G: elongasi geosentris 8°
	KurvaVisibDanjonElong      = 7.0    // DANJON-7T: elongasi toposentris 7°
	KurvaVisibQrnuElong        = 9.9    // QRNU-99G: elongasi geosentris 9,9°
	KurvaVisibRefraksiUfuk     = 0.5667 // refraksi ufuk baku (34′): ufuk hakiki +0,5667° di atas ufuk mar'i
)

// KurvaDefault: nilai bawaan diagram bila belum dihitung: sunAlt −0,8333, sunMari (tinggi mar'i pusat Matahari saat
// ghurub) −0,27, delta (paralaks tinggi Bulan) 0,9, moonSd 0,259, sunSd 0,267.
var KurvaDefault = KurvaRefs{SunAlt: -0.8333, SunMari: -0.27, Delta: 0.9, MoonSd: 0.259, SunSd: 0.267}

var kurvaVisibMonths = [12]string{
	"al-Muharram",
	"Shafar",
	"Rabiul Awwal",
	"Rabiul Akhir",
	"Jumadal Ula",
	"Jumadal Akhirah",
	"Rajab",
	"Syaban",
	"Ramadhan",
	"Syawwal",
	"Zulqadah",
	"Zulhijjah",
}

// KurvaVisibMonths: nama bulan Hijriah versi tab Kurva Visib (Java: K_KURVA_MONTHS). Salinan baru setiap pemanggilan.
func KurvaVisibMonths() []string {
	return slices.Clone(kurvaVisibMonths[:])
}

// KurvaVisibKriteria: daftar kriteria yang digambar diagram (_kCrits; Java: K_KURVA_KRITERIA). Salinan baru setiap
// pemanggilan.
func KurvaVisibKriteria() []KurvaKriteria {
	return []KurvaKriteria{
		{ID: "qrnu", Label: "QRNU-99G (2022)", ShortLabel: "QRNU-99G", AltMari: nil, Elong: KurvaVisibQrnuElong,
			GeoElong: true},
		{ID: "danjon", Label: "DANJON-7T (1932)", ShortLabel: "DANJON-7T", AltMari: nil,
			Elong: KurvaVisibDanjonElong, GeoElong: false},
		{ID: "istanbul", Label: "TURKI-58G (2016)", ShortLabel: "TURKI-58G", AltMari: Ptr(KurvaVisibIstanbulAlt),
			Elong: KurvaVisibIstanbulElong, GeoElong: true},
		{ID: "m364t", Label: "MABIMS-364T (2021)", ShortLabel: "MABIMS-364T",
			AltMari: Ptr(KurvaVisibMabims364AltMari), Elong: KurvaVisibMabims364Elong, GeoElong: false},
		{ID: "m364g", Label: "MABIMS/PERSIS/IRNU-364G (2023)", ShortLabel: "MABIMS/PERSIS/IRNU-364G",
			AltMari: Ptr(KurvaVisibMabims364AltMari), Elong: KurvaVisibMabims364Elong, GeoElong: true},
		{ID: "m238", Label: "MABIMS-238T (1992)", ShortLabel: "MABIMS-238T",
			AltMari: Ptr(KurvaVisibMabims238AltMari), Elong: KurvaVisibMabims238Elong, GeoElong: false},
	}
}

func kurvaVisibRad(d float64) float64 {
	return (d * math.Pi) / 180.0
}

func kurvaVisibDeg(r float64) float64 {
	return (r * 180.0) / math.Pi
}

// ToMari: tinggi hakiki → tinggi mar'i memakai refraksi library (P = 1010, T = 10 °C). Di bawah −1° nilai refraksi
// pada −1° dipakai konstan.
func (kurvaVisib) ToMari(h float64) float64 {
	var sunRef SunFunction
	return h + sunRef.AtmosphericRefractionFromAirlessAltitude(math.Max(h, -1.0), 1010, 10)
}

// OdehQ: q Odeh dari tinggi hakiki Bulan h, beda azimut daz, tinggi Matahari sunAlt (semua derajat) dan
// semidiameter Bulan moonSd (derajat). Elongasi dihitung dari segitiga bola.
func (kurvaVisib) OdehQ(h, daz, sunAlt, moonSd float64) float64 {
	cosE := math.Sin(kurvaVisibRad(h))*math.Sin(kurvaVisibRad(sunAlt)) +
		math.Cos(kurvaVisibRad(h))*math.Cos(kurvaVisibRad(sunAlt))*math.Cos(kurvaVisibRad(daz))
	w := moonSd * (1.0 - cosE) * 60.0
	f := -0.1018*w*w*w + 0.7319*w*w - 6.3226*w + 7.1651
	return h - sunAlt - f
}

// FromMari: kebalikan ToMari (bisection 40 langkah di [−3, 60]): tinggi mar'i → tinggi hakiki.
func (k kurvaVisib) FromMari(m float64) float64 {
	lo := -3.0
	hi := 60.0
	for range 40 {
		mid := (lo + hi) / 2.0
		if k.ToMari(mid) < m {
			lo = mid
		} else {
			hi = mid
		}
	}
	return (lo + hi) / 2.0
}

// DazPadaTinggi: beda azimut pada tinggi hakiki h untuk lingkaran elongasi elong yang berpusat di Matahari (tinggi
// hakiki sunAlt). Semua dalam bingkai tinggi hakiki.
func (kurvaVisib) DazPadaTinggi(h, elong, sunAlt float64) float64 {
	v := (math.Cos(kurvaVisibRad(elong)) - math.Sin(kurvaVisibRad(h))*math.Sin(kurvaVisibRad(sunAlt))) /
		(math.Cos(kurvaVisibRad(h)) * math.Cos(kurvaVisibRad(sunAlt)))
	return kurvaVisibDeg(math.Acos(extrasDclamp(v, -1.0, 1.0)))
}

// BatasZonaOdeh: batas zona Odeh (tinggi hakiki) pada beda azimut daz untuk ambang q = thr. nil = tidak ada (di atas
// 40°).
func (k kurvaVisib) BatasZonaOdeh(daz, thr, sunAlt, moonSd float64) *float64 {
	q := func(h float64) float64 { return k.OdehQ(h, daz, sunAlt, moonSd) }
	lo := -6.0
	hi := 40.0
	if q(lo) >= thr {
		return Ptr(lo)
	}
	if q(hi) < thr {
		return nil
	}
	for range 40 {
		m := (lo + hi) / 2.0
		if q(m) >= thr {
			hi = m
		} else {
			lo = m
		}
	}
	return Ptr((lo + hi) / 2.0)
}

// MemenuhiMabims364G: memenuhi MABIMS-364G (tinggi mar'i ≥ 3° dan elongasi geosentris ≥ 6,4°, sudah ijtimak).
func (kurvaVisib) MemenuhiMabims364G(p KurvaPoint) bool {
	return !p.Belum && p.AltMari >= KurvaVisibMabims364AltMari && p.EloGeo >= KurvaVisibMabims364Elong
}

// ZonaOdehDariQ: zona Odeh dari nilai q: A (≥ 5,65), B (≥ 2), C (≥ −0,96), D.
func (kurvaVisib) ZonaOdehDariQ(q float64) ZonaOdeh {
	if q >= 5.65 {
		return ZonaOdehA
	}
	if q >= 2.0 {
		return ZonaOdehB
	}
	if q >= -0.96 {
		return ZonaOdehC
	}
	return ZonaOdehD
}

// ZonaOdeh: zona Odeh lokasi (A–D) atau nil bila belum ijtimak.
func (k kurvaVisib) ZonaOdeh(p KurvaPoint) *ZonaOdeh {
	if p.Belum {
		return nil
	}
	return Ptr(k.ZonaOdehDariQ(k.OdehQ(p.AltTopo, p.Daz, p.SunAlt, p.MoonSd)))
}

// RefsFor: nilai acuan diagram (_refsFor): rata-rata tinggi Matahari hakiki & mar'i, semidiameter, dan paralaks
// Bulan (hanya lokasi yang sudah ijtimak).
func (kurvaVisib) RefsFor(pts []KurvaPoint) KurvaRefs {
	if len(pts) == 0 {
		return KurvaDefault
	}
	s := 0.0
	sm := 0.0
	sd := 0.0
	ssd := 0.0
	for _, p := range pts {
		s += p.SunAlt
		sm += p.SunMari
		sd += p.MoonSd
		ssd += p.SunSd
	}
	okN := 0
	dl := 0.0
	for _, p := range pts {
		if !p.Belum {
			dl += p.Par
			okN++
		}
	}
	n := float64(len(pts))
	delta := KurvaDefault.Delta
	if okN != 0 {
		delta = dl / float64(okN)
	}
	return KurvaRefs{SunAlt: s / n, SunMari: sm / n, Delta: delta, MoonSd: sd / n, SunSd: ssd / n}
}

// ComputeKurvaVisib: hitung posisi hilal saat ghurub untuk tiap lokasi. Tanggal acuan = tanggal sipil WIB (ijtimak +
// tbhHari); tbhHari tiap lokasi disesuaikan agar tanggal sipil lokalnya sama.
//
// CATATAN: aslinya memanggil HisabAwalBulanService.hitung() hanya untuk sunsetJD (= jdGhurubSyams(ijtimak[ΔT=0] +
// tbhKota, …)) dan geojdIjtimak (ijtimak dengan ΔT); di sini kedua nilai itu dihitung langsung dengan rumus yang sama
// (jauh lebih ringan). Lokasi yang gagal (panic) dilewati, sama seperti aslinya.
func (kurvaVisib) ComputeKurvaVisib(p KurvaVisibParams) KurvaVisibResult {
	blnH := p.BlnH
	thnH := p.ThnH
	tbhHari := p.TbhHari

	tz := 7.0 // tanggal sipil WIB
	var jdCalc JulianDay
	var mf MathFunction
	var dt DynamicalTime
	var moonFn MoonFunction
	var sunFn SunFunction

	approxIjt := moonFn.GeocentricConjunction(blnH, thnH, 0.0, "Ijtima")
	dT0 := dt.DeltaT(math.Floor(approxIjt) + 0.5)
	jdIjtRef := moonFn.GeocentricConjunction(blnH, thnH, dT0, "Ijtima")
	refDay := kurvaVisibCivilDay(jdIjtRef, tz, tbhHari)

	points := []KurvaPoint{}
	var meta *KurvaMeta

	for _, c := range p.Cities {
		func() {
			defer func() {
				// lokasi yang gagal dihitung dilewati
				_ = recover()
			}()
			lat := c.Lat
			lon := c.Lon
			elev := 0.0
			if c.Elev != nil {
				elev = *c.Elev
			}
			ctz := tz
			if c.Tz != nil {
				ctz = *c.Tz
			}
			tbhKota := float64(tbhHari) + (refDay - kurvaVisibCivilDay(jdIjtRef, ctz, tbhHari))

			// = HisabAwalBulanService.hitung(...).sunsetJD / .geojdIjtimak
			jdSunset := sunFn.JdGhurubSyams(approxIjt+tbhKota, lat, lon, elev, ctz)
			jdIjt := jdIjtRef

			dT := dt.DeltaT(jdSunset)
			pres := 1010.0
			temp := 10.0

			mTopo := moonFn.MoonTopocentricAltitude(jdSunset, dT, lon, lat, elev, pres, temp, "htc")
			mMari := moonFn.MoonTopocentricAltitude(jdSunset, dT, lon, lat, elev, pres, temp, "htoc")
			sTopo := sunFn.SunTopocentricAltitude(jdSunset, dT, lon, lat, elev, pres, temp, "htc")
			sMari := sunFn.SunTopocentricAltitude(jdSunset, dT, lon, lat, elev, pres, temp, "htoc")
			if !isFinite(mMari) || mTopo < -1.0 {
				mMari = mTopo
			}
			if !isFinite(sMari) {
				sMari = sTopo
			}

			eloGeo := moonFn.MoonSunGeocentricElongation(jdSunset, dT)
			eloTopo := moonFn.MoonSunTopocentricElongation(jdSunset, dT, lon, lat, elev)
			par := moonFn.ParallaxInTheMoonAltitude(jdSunset, dT, lon, lat, elev)

			daz := moonFn.MoonTopocentricAzimuth(jdSunset, dT, lon, lat, elev) -
				sunFn.SunTopocentricAzimuth(jdSunset, dT, lon, lat, elev)
			for daz > 180 {
				daz -= 360
			}
			for daz < -180 {
				daz += 360
			}

			sd := moonFn.MoonTopocentricSemidiameter(jdSunset, dT, lon, lat, elev)
			sunSd := sunFn.SunTopocentricSemidiameter(jdSunset, dT, lon, lat, elev)

			points = append(points, KurvaPoint{Key: c.Key, Name: c.Name, Prov: c.Prov, Daz: daz, AltTopo: mTopo,
				AltMari: mMari, EloGeo: eloGeo, EloTopo: eloTopo, SunAlt: sTopo, SunMari: sMari, MoonSd: sd,
				SunSd: sunSd, Par: par, Belum: jdSunset < jdIjt})

			if meta == nil {
				jdHitung := jdIjt + float64(tbhHari)
				meta = &KurvaMeta{
					Bulan:       kurvaVisibMonths[blnH-1] + " " + strconv.Itoa(thnH) + " H",
					IjtimakDate: jdCalc.Jdkm(jdIjt, tz, "THNMHYNS"),
					IjtimakTime: mf.Dhhms(parseFloat(jdCalc.Jdkm(jdIjt, tz, "JAMDES")), "HH:MM:SS", 0, ""),
					HitungDate:  jdCalc.Jdkm(jdHitung, tz, "THNMHYNS"),
				}
			}
		}()
	}

	return KurvaVisibResult{Points: points, Meta: meta}
}

func kurvaVisibCivilDay(jd, zone float64, tbhHari int) float64 {
	return math.Floor(jd + float64(tbhHari) + zone/24.0 + 0.5)
}
