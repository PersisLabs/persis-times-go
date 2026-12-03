package persistimes

// VisibilityAstro: pasangan objek Matahari/Bulan hasil VisibilityEngine.AstroUntukAkurasi
// (extras/visibility-engine.ts).
type VisibilityAstro struct {
	Sn SunLike  `json:"-"` // objek Matahari
	Mo MoonLike `json:"-"` // objek Bulan
}
