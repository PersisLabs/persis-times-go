package persistimes

// LatRowResult: port LatRowResult (extras/visibility-engine.ts): hasil satu baris lintang.
type LatRowResult struct {
	Lat float64 `json:"lat"` // lintang
	// Zones: batas bujur per zona (urutan sesuai ambang metode); 180 = seluruh baris, nil = kosong.
	Zones      []*float64 `json:"zones"`
	Merah      *float64   `json:"merah"`      // batas kurva merah (zona tak mungkin terlihat, di sisi timur)
	AltLines   []*float64 `json:"altLines"`   // batas garis ketinggian 0–5°
	Sunset00UT *float64   `json:"sunset00UT"` // bujur ghurub = 00:00 UT (hanya IR Turki/KHGT, selain itu nil)
}
