package persistimes

// TanggalHariRaya: port TanggalHariRaya (extras/hari-raya.ts): satu tanggal hari raya (TS memperluas TanggalSipil).
type TanggalHariRaya struct {
	Tahun   int    `json:"tahun"`
	Bulan   int    `json:"bulan"`   // 1–12
	Tanggal int    `json:"tanggal"` // 1–31
	Cjdn    int    `json:"cjdn"`    // CJDN tanggal itu
	Iso     string `json:"iso"`     // format yyyy-MM-ddT00:00:00.000
}
