package persistimes

// MoonPhaseEvent: port MoonPhaseEvent (extras/fase-bulan.ts). Tanggal & jam dalam waktu lokal tmZn.
type MoonPhaseEvent struct {
	Tahun   int     `json:"tahun"`
	Bulan   int     `json:"bulan"`
	Tanggal int     `json:"tanggal"`
	Hour    float64 `json:"hour"` // jam desimal lokal
	Kind    int     `json:"kind"` // 1 = Bulan Baru, 2 = Kuartir Pertama, 3 = Purnama, 4 = Kuartir Akhir
	JdUT    float64 `json:"jdUT"` // JD (UT) peristiwa
}
