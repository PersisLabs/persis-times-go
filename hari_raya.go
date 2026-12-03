package persistimes

import "math"

// HariRaya: port extras/hari-raya.ts (ramadan_helper.dart dan _cjdnAwalBulan / hitungHariRayaIsolate aplikasi
// PERSIS TIMES): tanggal hari raya berikutnya (1 Ramadan, 1 Syawal, 10 Zulhijah) menurut kalender pilihan: "mabims"
// | "turki" | "ummulqura" (selain itu → MABIMS; lihat KalenderKey). Deteksi malam Ramadan ada di RamadanHelper.
//
// TANGGAL: aslinya memakai DateTime lokal Dart (bergantung zona waktu perangkat). Di sini API memakai TANGGAL SIPIL
// murni (TanggalSipil) — yaitu tanggal kalender lokal pengguna — dan semua aritmetika hari dikerjakan tanpa zona,
// sehingga hasil tidak bergantung zona waktu mesin.
//
// Java memakai satu CalendarService statis (bercache); di Go setiap pemanggilan membuat CalendarService sendiri
// sehingga aman dipakai dari beberapa goroutine.
type hariRaya struct{}

// HariRaya: lihat hariRaya.
var HariRaya hariRaya

// Urutan target: nama, bulan Hijriah, tanggal Hijriah.
var (
	hariRayaNama  = [3]string{"ramadan", "fitri", "adha"}
	hariRayaBulan = [3]int{9, 10, 12}
	hariRayaHari  = [3]int{1, 1, 10}
)

// AbqKalender: JD awal bulan Hijriah (abq) menurut kalender key.
func (hariRaya) AbqKalender(key string, blnH, thnH int) float64 {
	var cal CalendarService
	return hariRayaAbq(&cal, key, blnH, thnH)
}

func hariRayaAbq(cal *CalendarService, key string, blnH, thnH int) float64 {
	switch key {
	case "turki":
		return cal.AbqTurki(blnH, thnH)
	case "ummulqura":
		return cal.AbqUmmulQura(blnH, thnH)
	default:
		return cal.AbqMabims(blnH, thnH)
	}
}

// CjdnAwalBulan: CJDN tanggal 1 bulan Hijriah blnH/thnH menurut kalender key (_cjdnAwalBulan).
func (hariRaya) CjdnAwalBulan(key string, blnH, thnH int) int {
	var cal CalendarService
	return hariRayaCjdnAwalBulan(&cal, key, blnH, thnH)
}

func hariRayaCjdnAwalBulan(cal *CalendarService, key string, blnH, thnH int) int {
	return dartToInt(math.Floor(hariRayaAbq(cal, key, blnH, thnH) + 0.5))
}

// HariRayaBerikutnya: cari tanggal Masehi berikutnya (≥ hariIni) untuk 1 Ramadan, 1 Syawal, dan 10 Zulhijah
// (hitungHariRayaIsolate). hariIni = tanggal sipil lokal pengguna.
//
// CATATAN: aslinya CJDN hari ini = today.difference(DateTime(1970,1,1)).inDays + 2440588 pada waktu lokal; di zona
// ber-DST selisih bisa kurang 1 jam sehingga inDays terpotong satu hari. Nilai itu hanya untuk menaksir tahun
// Hijriah, jadi hasil akhir praktis tidak terpengaruh.
func (hariRaya) HariRayaBerikutnya(key string, hariIni TanggalSipil) HariRayaBerikutnya {
	var cal CalendarService
	today := extrasNormalisasiTanggal(hariIni.Tahun, hariIni.Bulan, hariIni.Tanggal)
	cjdnToday := extrasTanggalKeCjdn(today.Tahun, today.Bulan, today.Tanggal)
	hyEst := dartToInt(math.Floor(float64(cjdnToday-1948440)/354.367) + 1)

	var out [3]*TanggalHariRaya
	for ti := range hariRayaNama {
		month := hariRayaBulan[ti]
		day := hariRayaHari[ti]
		for hy := hyEst - 1; hy <= hyEst+2; hy++ {
			cjdn := hariRayaCjdnAwalBulan(&cal, key, month, hy) + (day - 1)
			if cjdn >= cjdnToday {
				t := extrasCjdnKeTanggalSipil(cjdn)
				out[ti] = &TanggalHariRaya{Tahun: t.Tahun, Bulan: t.Bulan, Tanggal: t.Tanggal, Cjdn: cjdn,
					Iso: extrasIsoTanggal(t)}
				break
			}
		}
	}
	return HariRayaBerikutnya{Ramadan: out[0], Fitri: out[1], Adha: out[2]}
}

// HitungHariRaya: bentuk keluaran persis hitungHariRayaIsolate: {ramadan, fitri, adha} → string ISO lokal (kunci
// yang tidak ditemukan tidak ada). Urutan kunci TS/Java: ramadan, fitri, adha.
func (h hariRaya) HitungHariRaya(key string, hariIni TanggalSipil) map[string]string {
	r := h.HariRayaBerikutnya(key, hariIni)
	v := [3]*TanggalHariRaya{r.Ramadan, r.Fitri, r.Adha}
	out := map[string]string{}
	for i, nama := range hariRayaNama {
		if v[i] != nil {
			out[nama] = v[i].Iso
		}
	}
	return out
}
