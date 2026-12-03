package persistimes

// TanggalSipil: port TanggalSipil (extras/internal.ts): tanggal sipil (kalender Masehi/Gregorian proleptik) tanpa jam
// dan tanpa zona waktu.
type TanggalSipil struct {
	Tahun   int `json:"tahun"`   // mis. 2026
	Bulan   int `json:"bulan"`   // 1–12
	Tanggal int `json:"tanggal"` // 1–31
}
