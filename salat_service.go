package persistimes

import (
	"strings"
	"time"
)

// SalatService: port SalatService (persis_times/lib/src/service/salat_service.dart).
//
// Untuk kode baru, pakai API bertipe dengan Ihtiyath dan time.Time:
//
//	var salat persistimes.SalatService
//	hari := salat.WaktuSalatHarianTanggal(time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC), gLon, gLat, elev, tmZn,
//		persistimes.PrayerMethodPersatuanIslam, persistimes.Ihtiyath{Subuh: 2, Magrib: 2})
//	jadwal := salat.JadwalSalat(awal, akhir, gLon, gLat, elev, tmZn, persistimes.PrayerMethodKemenagRI,
//		persistimes.Ihtiyath{})
//
// WaktuSalatHarian (8 parameter *int ihty*) dan GetSalatRange adalah API paritas Dart (urutan parameter sama dengan
// TS) dan tetap dipertahankan. Nilai nol siap dipakai dan aman dipakai bersamaan (setiap pemanggilan membuat
// WaktuSalat/CalendarService sendiri).
type SalatService struct {
	julianDay JulianDay
}

// WaktuSalatHarian: waktu salat harian (API paritas).
//
// prayerMethod = opsi hm Subuh dan Isya. ihty* nil = 0 menit. ihtyDuha diabaikan (Dart memakai ihtySyuruk untuk
// Duha); ihtyNisfu diabaikan (Dart memakai ihtyMagrib untuk Nisfu Lail). isRamadan nil = deteksi otomatis dari
// tanggal (hanya dipakai untuk metode yang Isya-nya berbasis interval setelah Magrib, mis. Ummul Qura).
// Default Dart: semua ihty* dan isRamadan nil.
func (s *SalatService) WaktuSalatHarian(tglM, blnM, thnM int, gLon, gLat, elev, tmZn float64,
	prayerMethod PrayerMethod, ihtySubuh, ihtySyuruk, ihtyDuha, ihtyZuhur, ihtyAsar, ihtyMagrib, ihtyIsya,
	ihtyNisfu *int, isRamadan *bool) SalatDailyResult {
	var ws WaktuSalat

	subuh := salatServiceApplyIhtiyath(&ws,
		ws.Subuh(tglM, blnM, thnM, gLon, gLat, tmZn, Ptr(prayerMethod.HmSubuh)), salatServiceOrZero(ihtySubuh))
	syuruk := salatServiceApplyIhtiyath(&ws, ws.Syuruk(tglM, blnM, thnM, gLon, gLat, elev, tmZn),
		salatServiceOrZero(ihtySyuruk))
	// CATATAN: Dart memakai ihtySyuruk untuk Duha (ihtyDuha diabaikan).
	duha := salatServiceApplyIhtiyath(&ws, ws.Duha(tglM, blnM, thnM, gLon, gLat, elev, tmZn),
		salatServiceOrZero(ihtySyuruk))

	zuhur := salatServiceApplyIhtiyath(&ws, ws.Zuhur(tglM, blnM, thnM, gLon, tmZn), salatServiceOrZero(ihtyZuhur))
	asar := salatServiceApplyIhtiyath(&ws, ws.Asar(tglM, blnM, thnM, gLon, gLat, tmZn), salatServiceOrZero(ihtyAsar))
	magrib := salatServiceApplyIhtiyath(&ws, ws.Magrib(tglM, blnM, thnM, gLon, gLat, elev, tmZn),
		salatServiceOrZero(ihtyMagrib))

	// ISYA
	// - Metode berbasis sudut: dari ketinggian Matahari (hmIsya).
	// - Metode berbasis interval (Ummul Qura): Magrib + 90 menit, atau + 120 menit saat Ramadan.
	var isya SalatValue
	if prayerMethod.IsyaBerbasisInterval() {
		// Magrib mentah (sebelum ihtiyath), supaya tepat 90/120 menit.
		magribRaw := ws.Magrib(tglM, blnM, thnM, gLon, gLat, elev, tmZn)
		if !magribRaw.IsNormal() {
			isya = magribRaw
		} else {
			var ramadan bool
			if isRamadan != nil {
				ramadan = *isRamadan
			} else {
				ramadan = s.isRamadanMalam(tglM, blnM, thnM)
			}
			menit := *prayerMethod.IsyaMenitSetelahMagrib
			if ramadan && prayerMethod.IsyaMenitSetelahMagribRamadan != nil {
				menit = *prayerMethod.IsyaMenitSetelahMagribRamadan
			}
			isya = salatServiceApplyIhtiyath(&ws,
				SalatValue{Ptr(*magribRaw.Time + float64(menit)/60.0), SalatStatusNormal},
				salatServiceOrZero(ihtyIsya))
		}
	} else {
		isya = salatServiceApplyIhtiyath(&ws, ws.Isya(tglM, blnM, thnM, gLon, gLat, tmZn, Ptr(prayerMethod.HmIsya)),
			salatServiceOrZero(ihtyIsya))
	}

	// CATATAN: Dart memakai ihtyMagrib untuk Nisfu Lail (ihtyNisfu diabaikan).
	nisfu := salatServiceApplyIhtiyath(&ws,
		ws.NisfuLail(tglM, blnM, thnM, gLon, gLat, elev, tmZn, prayerMethod), salatServiceOrZero(ihtyMagrib))

	return SalatDailyResult{subuh, syuruk, duha, zuhur, asar, magrib, isya, nisfu}
}

// WaktuSalatHarianIhtiyath: waktu salat harian dengan Ihtiyath (Ihtiyath{} = tanpa ihtiyath).
//
// isRamadan nil = deteksi otomatis; hanya berpengaruh untuk metode yang Isya-nya berbasis interval setelah Magrib
// (mis. Ummul Qura: 90 menit, 120 menit saat Ramadan).
func (s *SalatService) WaktuSalatHarianIhtiyath(tglM, blnM, thnM int, gLon, gLat, elev, tmZn float64,
	prayerMethod PrayerMethod, ihtiyath Ihtiyath, isRamadan *bool) SalatDailyResult {
	return s.harian(tglM, blnM, thnM, gLon, gLat, elev, tmZn, prayerMethod, ihtiyath, isRamadan)
}

// WaktuSalatHarianTanggal: waktu salat harian untuk tanggal t (hanya Year/Month/Day dari t yang dipakai, zona
// waktu t diabaikan) dengan Ihtiyath; Ramadan dideteksi otomatis.
func (s *SalatService) WaktuSalatHarianTanggal(t time.Time, gLon, gLat, elev, tmZn float64,
	prayerMethod PrayerMethod, ihtiyath Ihtiyath) SalatDailyResult {
	return s.harian(t.Day(), int(t.Month()), t.Year(), gLon, gLat, elev, tmZn, prayerMethod, ihtiyath, nil)
}

func (s *SalatService) harian(tglM, blnM, thnM int, gLon, gLat, elev, tmZn float64, prayerMethod PrayerMethod,
	i Ihtiyath, isRamadan *bool) SalatDailyResult {
	return s.WaktuSalatHarian(tglM, blnM, thnM, gLon, gLat, elev, tmZn, prayerMethod, &i.Subuh, &i.Syuruk, nil,
		&i.Zuhur, &i.Asar, &i.Magrib, &i.Isya, nil, isRamadan)
}

func salatServiceApplyIhtiyath(ws *WaktuSalat, value SalatValue, iht int) SalatValue {
	if value.Status != SalatStatusNormal {
		return value
	}
	newTime := ws.IhtiyathShalat(*value.Time, iht)
	return SalatValue{Ptr(newTime), SalatStatusNormal}
}

func salatServiceOrZero(x *int) int {
	if x != nil {
		return *x
	}
	return 0
}

// isRamadanMalam: apakah malam setelah Magrib pada tanggal Masehi ini sudah Ramadan? Hari Hijriah dimulai saat
// Magrib, jadi Isya pada sore tanggal D termasuk tanggal Hijriah D+1.
//
// Dart: DateTime(thn, bln, tgl).add(Duration(days: 1)) (waktu lokal). Di sini time.Date UTC (tanpa DST), sama
// dengan LocalDate Java; normalisasi overflow (mis. tgl 32 atau bln 13) sama dengan Dart. Galat/panic → false.
func (s *SalatService) isRamadanMalam(tgl, bln, thn int) (ramadan bool) {
	defer func() {
		if r := recover(); r != nil {
			ramadan = false
		}
	}()
	besok := time.Date(thn, time.Month(1+(bln-1)), 1+(tgl-1)+1, 0, 0, 0, 0, time.UTC)
	var cal CalendarService
	raw := cal.ServiceKalenderHijriahMABIMS(besok.Day(), int(besok.Month()), besok.Year())
	parts := strings.Split(raw, "|")
	teks := raw
	if len(parts) > 1 {
		teks = parts[1]
	}
	return strings.Contains(strings.ToLower(teks), "ramad") // Ramadan / Ramadhan
}

// ── SALAT TAHUNAN ATAU RENTANG ──

// GetSalatRange: waktu salat untuk rentang tanggal (API paritas). Satu baris per hari: "jd" (float64) lalu "subuh"
// … "nisfuLail", masing-masing jam desimal (float64) bila normal, atau nama status (string, SalatStatus.Value()).
// Map Go tidak berurutan; urutan kunci Dart: jd, subuh, syuruk, duha, zuhur, asar, magrib, isya, nisfuLail.
//
// CATATAN: ihtyDuha & ihtyNisfu tidak diteruskan (sama seperti Dart). Default Dart: semua ihty* nil.
func (s *SalatService) GetSalatRange(tglAwal, blnAwal, thnAwal, tglAkhir, blnAkhir, thnAkhir int,
	gLon, gLat, elev, tmZn float64, prayerMethod PrayerMethod, ihtySubuh, ihtySyuruk, ihtyDuha, ihtyZuhur,
	ihtyAsar, ihtyMagrib, ihtyIsya, ihtyNisfu *int) []map[string]any {
	iht := Ihtiyath{salatServiceOrZero(ihtySubuh), salatServiceOrZero(ihtySyuruk), salatServiceOrZero(ihtyZuhur),
		salatServiceOrZero(ihtyAsar), salatServiceOrZero(ihtyMagrib), salatServiceOrZero(ihtyIsya)}
	results := []map[string]any{}
	for _, h := range s.rentang(tglAwal, blnAwal, thnAwal, tglAkhir, blnAkhir, thnAkhir, gLon, gLat, elev, tmZn,
		prayerMethod, iht) {
		daily := h.Waktu
		results = append(results, map[string]any{
			"jd":        h.Jd,
			"subuh":     salatServiceV(daily.Subuh),
			"syuruk":    salatServiceV(daily.Syuruk),
			"duha":      salatServiceV(daily.Duha),
			"zuhur":     salatServiceV(daily.Zuhur),
			"asar":      salatServiceV(daily.Asar),
			"magrib":    salatServiceV(daily.Magrib),
			"isya":      salatServiceV(daily.Isya),
			"nisfuLail": salatServiceV(daily.NisfuLail),
		})
	}
	return results
}

// JadwalSalat: jadwal salat dari awal sampai akhir (inklusif), satu SalatHarian per hari. Hanya Year/Month/Day
// dari awal/akhir yang dipakai. Ramadan dideteksi otomatis per hari. Pengganti bertipe untuk GetSalatRange.
func (s *SalatService) JadwalSalat(awal, akhir time.Time, gLon, gLat, elev, tmZn float64,
	prayerMethod PrayerMethod, ihtiyath Ihtiyath) []SalatHarian {
	return s.rentang(awal.Day(), int(awal.Month()), awal.Year(), akhir.Day(), int(akhir.Month()), akhir.Year(),
		gLon, gLat, elev, tmZn, prayerMethod, ihtiyath)
}

func (s *SalatService) rentang(tglAwal, blnAwal, thnAwal, tglAkhir, blnAkhir, thnAkhir int,
	gLon, gLat, elev, tmZn float64, prayerMethod PrayerMethod, iht Ihtiyath) []SalatHarian {
	results := []SalatHarian{}

	jdStart := s.julianDay.Kmjd(float64(tglAwal), float64(blnAwal), float64(thnAwal), 12.0, tmZn)
	jdEnd := s.julianDay.Kmjd(float64(tglAkhir), float64(blnAkhir), float64(thnAkhir), 12.0, tmZn)

	for jd := jdStart; jd <= jdEnd; jd += 1.0 {
		tgl := atoi(s.julianDay.Jdkm(jd, tmZn, "TGL"))
		bln := atoi(s.julianDay.Jdkm(jd, tmZn, "BLN"))
		thn := atoi(s.julianDay.Jdkm(jd, tmZn, "THN"))

		// isRamadan tidak diisi: dideteksi otomatis per hari.
		// CATATAN: ihtyDuha & ihtyNisfu tidak diteruskan (sama seperti Dart).
		daily := s.harian(tgl, bln, thn, gLon, gLat, elev, tmZn, prayerMethod, iht, nil)
		results = append(results, SalatHarian{tgl, bln, thn, jd, daily})
	}

	return results
}

func salatServiceV(v SalatValue) any {
	if v.IsNormal() {
		return *v.Time
	}
	return v.Status.Value()
}
