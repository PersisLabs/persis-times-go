package persistimes

import "time"

// SalatHarian: satu baris jadwal salat dari SalatService.JadwalSalat.
//
// Tanggal mengikuti kalender Masehi library: Gregorian sejak 15 Oktober 1582, Julian sebelumnya. Tahun astronomis
// (0 = 1 SM). Jd = Julian Day tengah hari lokal tanggal tersebut.
type SalatHarian struct {
	Tanggal int              `json:"tanggal"` // 1–31
	Bulan   int              `json:"bulan"`   // 1–12
	Tahun   int              `json:"tahun"`
	Jd      float64          `json:"jd"`
	Waktu   SalatDailyResult `json:"waktu"`
}

// TanggalMasehi: tanggal sebagai time.Time pukul 00.00 UTC (kalender Gregorian proleptik). Untuk tanggal sebelum
// 15 Oktober 1582 nilainya bisa berbeda dari Tanggal/Bulan; tanggal Julian yang tidak ada di Gregorian
// (mis. 29 Februari 1500) dinormalisasi time.Date menjadi 1 Maret (Java melempar DateTimeException).
func (h SalatHarian) TanggalMasehi() time.Time {
	return time.Date(h.Tahun, time.Month(h.Bulan), h.Tanggal, 0, 0, 0, 0, time.UTC)
}
