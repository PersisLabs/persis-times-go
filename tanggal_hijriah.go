package persistimes

import "strconv"

// TanggalHijriah: tanggal Hijriah aritmetik (urfi), hasil JulianDay.JdKeHijriah / CjdnKeHijriah.
type TanggalHijriah struct {
	Tanggal   int    `json:"tanggal"`   // 1–30
	Bulan     int    `json:"bulan"`     // 1–12
	Tahun     int    `json:"tahun"`     // tahun Hijriah
	NamaBulan string `json:"namaBulan"` // lihat NamaBulanHijriah
	NamaHari  string `json:"namaHari"`  // Senin … Ahad
	Pasaran   string `json:"pasaran"`   // Legi, Pahing, Pon, Wage, Kliwon
}

// Format, mis. "Kamis, 22 Jumadal Akhirah 1448" (sama dengan Jdkh tanpa optResult).
func (h TanggalHijriah) Format() string {
	return h.NamaHari + ", " + strconv.Itoa(h.Tanggal) + " " + h.NamaBulan + " " + strconv.Itoa(h.Tahun)
}

// String sama dengan Format.
func (h TanggalHijriah) String() string {
	return h.Format()
}
