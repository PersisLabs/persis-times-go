package persistimes

import (
	"math"
	"strconv"
)

// RamadanHelper: port RamadanHelper (extras/hari-raya.ts, ramadan_helper.dart): deteksi Ramadan. Dipakai untuk Isya
// berbasis interval (Ummul Qura): 90 menit setelah Magrib, atau 120 menit pada bulan Ramadan. Buat satu nilai per
// proses hitung; rentang Ramadan per tahun Hijriah di-cache, jadi method memakai receiver pointer dan satu nilai
// RamadanHelper tidak aman dipakai bersamaan dari beberapa goroutine. Nilai nol siap dipakai.
type RamadanHelper struct {
	jd    JulianDay
	cal   CalendarService
	cache map[string]RentangRamadan
}

// Rentang: CJDN 1 Ramadan (awal) dan 1 Syawal (akhir, eksklusif).
func (r *RamadanHelper) Rentang(key string, thnH int) RentangRamadan {
	ck := key + ":" + strconv.Itoa(thnH)
	if cached, ok := r.cache[ck]; ok {
		return cached
	}
	res := RentangRamadan{
		Awal:  dartToInt(math.Floor(hariRayaAbq(&r.cal, key, 9, thnH) + 0.5)),
		Akhir: dartToInt(math.Floor(hariRayaAbq(&r.cal, key, 10, thnH) + 0.5)),
	}
	if r.cache == nil {
		r.cache = map[string]RentangRamadan{}
	}
	r.cache[ck] = res
	return res
}

// IsRamadanMalam: apakah malam setelah Magrib pada tanggal Masehi (tgl, bln, thn) sudah Ramadan? Hari Hijriah
// dimulai saat Magrib, jadi Isya pada sore tanggal D termasuk tanggal Hijriah D+1. Galat internal (panic) → false,
// seperti catch RuntimeException Java.
//
// CATATAN: aslinya DateTime(thn, bln, tgl).add(Duration(days: 1)) (lokal) — di zona ber-DST bisa tetap di tanggal
// yang sama pada hari pergantian DST. Di sini memakai hari sipil berikutnya.
func (r *RamadanHelper) IsRamadanMalam(tgl, bln, thn int, key string) (res bool) {
	defer func() {
		if recover() != nil {
			res = false
		}
	}()
	besok := extrasNormalisasiTanggal(thn, bln, tgl+1)
	jdv := r.jd.Kmjd(float64(besok.Tanggal), float64(besok.Bulan), float64(besok.Tahun), 0.0, 0.0)
	cjdn := math.Floor(jdv + 0.5)
	thnH := r.jd.CjdnKeHijriah(cjdn).Tahun
	rr := r.Rentang(key, thnH)
	return cjdn >= float64(rr.Awal) && cjdn < float64(rr.Akhir)
}
