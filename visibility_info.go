package persistimes

// VisibilityInfo: bagian info dari VisibilityResult (extras/visibility-engine.ts).
type VisibilityInfo struct {
	JdIjtimak             float64  `json:"jdIjtimak"`             // JD ijtimak geosentris
	TglM                  int      `json:"tglM"`                  // tanggal Masehi hitung
	BlnM                  int      `json:"blnM"`                  // bulan Masehi hitung
	ThnM                  int      `json:"thnM"`                  // tahun Masehi hitung
	JdFajarNZ             *float64 `json:"jdFajarNZ"`             // JD (UT) fajar Selandia Baru (hanya IR Turki/KHGT)
	IjtimakSebelumFajarNZ *bool    `json:"ijtimakSebelumFajarNZ"` // ijtimak sebelum fajar NZ (hanya IR Turki/KHGT)
}
