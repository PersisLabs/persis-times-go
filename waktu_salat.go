package persistimes

import "math"

// WaktuSalat: port WaktuSalat (persis_times/lib/src/core/prayer/waktu_salat.dart).
//
// Semua waktu dalam jam desimal waktu lokal (tmZn). Iterasi 3 kali dengan ΔT, perata waktu (EoT), dan deklinasi
// Matahari pada saat perkiraan. Nilai nol siap dipakai. Field Sn menyimpan cache, jadi method memakai receiver
// pointer dan satu nilai WaktuSalat tidak aman dipakai bersamaan dari beberapa goroutine.
type WaktuSalat struct {
	JulianDay JulianDay
	Mf        MathFunction
	Dt        DynamicalTime
	Sn        SunFunction
}

// ── ZUHUR ──

// Zuhur: waktu Zuhur.
func (w *WaktuSalat) Zuhur(tglM, blnM, thnM int, gLon, tmZn float64) SalatValue {
	zhr := 12.0

	for i := 1; i <= 3; i++ {
		jd := w.JulianDay.Kmjd(float64(tglM), float64(blnM), float64(thnM), zhr, tmZn)
		jde := jd + w.Dt.DeltaT(jd)/86400
		eoT := w.Sn.EquationOfTime(jde, 0.0)
		kwd := (gLon - tmZn*15.0) / 15.0

		zhr = 12 - eoT - kwd
	}

	return SalatValue{Ptr(zhr), SalatStatusNormal}
}

// ── ASAR ──

// Asar: waktu Asar (bayangan = panjang benda + bayangan saat zawal).
func (w *WaktuSalat) Asar(tglM, blnM, thnM int, gLon, gLat, tmZn float64) SalatValue {
	mf := w.Mf
	asr := 15.0

	for i := 1; i <= 3; i++ {
		jd := w.JulianDay.Kmjd(float64(tglM), float64(blnM), float64(thnM), asr, tmZn)
		jde := jd + w.Dt.DeltaT(jd)/86400
		eoT := w.Sn.EquationOfTime(jde, 0.0)
		dec := w.Sn.SunGeocentricDeclination(jde, 0.0)
		kwd := (gLon - tmZn*15.0) / 15.0

		zm := math.Abs(gLat - dec)
		hm := mf.Deg(math.Atan(1 / (math.Tan(mf.Rad(zm)) + 1)))

		cost := -math.Tan(mf.Rad(gLat)) * math.Tan(mf.Rad(dec))

		costm := cost + math.Sin(mf.Rad(hm))/math.Cos(mf.Rad(gLat))/math.Cos(mf.Rad(dec))

		// CATATAN: Dart memeriksa `cost` (tanpa suku ketinggian), bukan `costm`;
		// bila |costm| > 1 hasilnya NaN dengan status normal. Dipertahankan demi paritas.
		if cost < -1 {
			return SalatValue{nil, SalatStatusUp}
		}

		if cost > 1 {
			return SalatValue{nil, SalatStatusDown}
		}

		tm := mf.Deg(math.Acos(costm))
		asr = 12 - eoT + tm/15.0 - kwd
	}

	return SalatValue{Ptr(asr), SalatStatusNormal}
}

// ── MAGRIB ──

// Magrib: waktu Magrib (terbenam Matahari, dengan koreksi semidiameter, refraksi 34,5′, dan kerendahan ufuk).
func (w *WaktuSalat) Magrib(tglM, blnM, thnM int, gLon, gLat, elev, tmZn float64) SalatValue {
	mf := w.Mf
	mgr := 18.0

	for i := 1; i <= 3; i++ {
		jd := w.JulianDay.Kmjd(float64(tglM), float64(blnM), float64(thnM), mgr, tmZn)
		jde := jd + w.Dt.DeltaT(jd)/86400.0
		eoT := w.Sn.EquationOfTime(jde, 0.0)
		dec := w.Sn.SunGeocentricDeclination(jde, 0.0)
		sd := w.Sn.SunGeocentricSemidiameter(jde, 0.0)
		kwd := (gLon - tmZn*15.0) / 15.0

		dip := (1.76 / 60.0) * math.Sqrt(elev)
		hm := -(sd + 34.5/60.0 + dip)

		costm := -math.Tan(mf.Rad(gLat))*math.Tan(mf.Rad(dec)) +
			math.Sin(mf.Rad(hm))/math.Cos(mf.Rad(gLat))/math.Cos(mf.Rad(dec))

		if costm < -1 {
			return SalatValue{nil, SalatStatusUp}
		}

		if costm > 1 {
			return SalatValue{nil, SalatStatusDown}
		}

		tm := mf.Deg(math.Acos(costm))
		mgr = 12 - eoT + tm/15.0 - kwd
	}

	return SalatValue{Ptr(mgr), SalatStatusNormal}
}

// ── ISYA ──

// Isya: waktu Isya. hm = ketinggian Matahari saat Isya (nil = default Dart -18°).
func (w *WaktuSalat) Isya(tglM, blnM, thnM int, gLon, gLat, tmZn float64, hm *float64) SalatValue {
	mf := w.Mf
	isy := 19.0
	hmValue := -18.0
	if hm != nil {
		hmValue = *hm
	}

	for i := 1; i <= 3; i++ {
		jd := w.JulianDay.Kmjd(float64(tglM), float64(blnM), float64(thnM), isy, tmZn)
		jde := jd + w.Dt.DeltaT(jd)/86400.0
		eoT := w.Sn.EquationOfTime(jde, 0.0)
		dec := w.Sn.SunGeocentricDeclination(jde, 0.0)
		kwd := (gLon - tmZn*15.0) / 15.0

		costm := -math.Tan(mf.Rad(gLat))*math.Tan(mf.Rad(dec)) +
			math.Sin(mf.Rad(hmValue))/math.Cos(mf.Rad(gLat))/math.Cos(mf.Rad(dec))

		if costm < -1 {
			return SalatValue{nil, SalatStatusBright}
		}

		if costm > 1 {
			return SalatValue{nil, SalatStatusDark}
		}

		tm := mf.Deg(math.Acos(costm))
		isy = 12 - eoT + tm/15.0 - kwd
	}

	return SalatValue{Ptr(isy), SalatStatusNormal}
}

// ── SUBUH ──

// Subuh: waktu Subuh. hm = ketinggian Matahari saat Subuh (nil = default Dart -20°).
func (w *WaktuSalat) Subuh(tglM, blnM, thnM int, gLon, gLat, tmZn float64, hm *float64) SalatValue {
	mf := w.Mf
	sbh := 4.0
	hmValue := -20.0
	if hm != nil {
		hmValue = *hm
	}

	for i := 1; i <= 3; i++ {
		jd := w.JulianDay.Kmjd(float64(tglM), float64(blnM), float64(thnM), sbh, tmZn)
		jde := jd + w.Dt.DeltaT(jd)/86400.0
		eoT := w.Sn.EquationOfTime(jde, 0.0)
		dec := w.Sn.SunGeocentricDeclination(jde, 0.0)
		kwd := (gLon - tmZn*15.0) / 15.0

		costm := -math.Tan(mf.Rad(gLat))*math.Tan(mf.Rad(dec)) +
			math.Sin(mf.Rad(hmValue))/math.Cos(mf.Rad(gLat))/math.Cos(mf.Rad(dec))

		if costm < -1 {
			return SalatValue{nil, SalatStatusBright}
		}

		if costm > 1 {
			return SalatValue{nil, SalatStatusDark}
		}

		tm := mf.Deg(math.Acos(costm))
		sbh = 12 - eoT - tm/15.0 - kwd
	}

	return SalatValue{Ptr(sbh), SalatStatusNormal}
}

// ── SYURUK (terbit Matahari) ──

// Syuruk: waktu terbit Matahari.
func (w *WaktuSalat) Syuruk(tglM, blnM, thnM int, gLon, gLat, elev, tmZn float64) SalatValue {
	mf := w.Mf
	syk := 6.0

	for i := 1; i <= 3; i++ {
		jd := w.JulianDay.Kmjd(float64(tglM), float64(blnM), float64(thnM), syk, tmZn)
		jde := jd + w.Dt.DeltaT(jd)/86400.0
		eoT := w.Sn.EquationOfTime(jde, 0.0)
		dec := w.Sn.SunGeocentricDeclination(jde, 0.0)
		sd := w.Sn.SunGeocentricSemidiameter(jde, 0.0)
		kwd := (gLon - tmZn*15.0) / 15.0

		dip := (1.76 / 60.0) * math.Sqrt(elev)
		hm := -(sd + 34.5/60.0 + dip)

		costm := -math.Tan(mf.Rad(gLat))*math.Tan(mf.Rad(dec)) +
			math.Sin(mf.Rad(hm))/math.Cos(mf.Rad(gLat))/math.Cos(mf.Rad(dec))

		if costm < -1 {
			return SalatValue{nil, SalatStatusUp}
		}

		if costm > 1 {
			return SalatValue{nil, SalatStatusDown}
		}

		tm := mf.Deg(math.Acos(costm))
		syk = 12 - eoT - tm/15.0 - kwd
	}

	return SalatValue{Ptr(syk), SalatStatusNormal}
}

// ── DUHA (syuruk + 15 menit) ──

// Duha: Syuruk + 15 menit.
func (w *WaktuSalat) Duha(tglM, blnM, thnM int, gLon, gLat, elev, tmZn float64) SalatValue {
	wSyk := w.Syuruk(tglM, blnM, thnM, gLon, gLat, elev, tmZn)

	if !wSyk.IsNormal() {
		return SalatValue{nil, SalatStatusInvalid}
	}

	duh := *wSyk.Time + 15/60.0

	return SalatValue{Ptr(duh), SalatStatusNormal}
}

// ── NISFU LAIL (tengah malam Magrib–Subuh) ──

// NisfuLail: tengah malam antara Magrib dan Subuh.
func (w *WaktuSalat) NisfuLail(tglM, blnM, thnM int, gLon, gLat, elev, tmZn float64, prayerMethod PrayerMethod) SalatValue {
	wMgb := w.Magrib(tglM, blnM, thnM, gLon, gLat, elev, tmZn)
	wSbh := w.Subuh(tglM, blnM, thnM, gLon, gLat, tmZn, Ptr(prayerMethod.HmSubuh))

	if !wMgb.IsNormal() || !wSbh.IsNormal() {
		return SalatValue{nil, SalatStatusInvalid}
	}

	// CATATAN: Subuh yang dipakai adalah Subuh tanggal yang sama (pagi hari),
	// bukan Subuh esok hari — sama seperti Dart.
	intr := w.Mf.Mod(*wSbh.Time-*wMgb.Time, 24.0) / 2.0
	nisf := *wMgb.Time + intr

	return SalatValue{Ptr(nisf), SalatStatusNormal}
}

// IhtiyathShalat: ihtiyath: buang detik (floor ke menit) lalu tambah ihtiyath menit.
//
// CATATAN: seperti Dart, hanya kasus uMin == 60 yang dinormalisasi; menit > 60 (ihtiyath besar) atau negatif
// tidak dirapikan, tetapi nilai jam desimal tetap benar.
func (w *WaktuSalat) IhtiyathShalat(jamDesWs float64, ihtiyath int) float64 {
	uDHrs := jamDesWs
	uHrs := math.Floor(jamDesWs)
	uDMin := (uDHrs - uHrs) * 60.0
	uMin := math.Floor(uDMin) + float64(ihtiyath)

	if uMin == 60.0 {
		uMin = 0.0
		uHrs = uHrs + 1.0
	}

	iht := uHrs + uMin/60
	return iht
}
