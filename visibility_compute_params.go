package persistimes

// VisibilityComputeParams: port VisibilityComputeParams (extras/visibility-engine.ts). Field opsional boleh nil
// (default: LatStep 3, Method "Odeh", SubuhAngle −18, Akurasi "Akurasi Sedang").
type VisibilityComputeParams struct {
	BlnH       int      `json:"blnH"`       // bulan Hijriah
	ThnH       int      `json:"thnH"`       // tahun Hijriah
	TbhHari    int      `json:"tbhHari"`    // tambahan hari dari ijtimak geosentris (0 = hari ijtimak)
	LatStep    *float64 `json:"latStep"`    // jarak antar baris lintang (derajat); lintang 65° s/d −65°
	Method     *string  `json:"method"`     // metode/kriteria (lihat VisibilityMethod)
	SubuhAngle *float64 `json:"subuhAngle"` // sudut tinggi Matahari saat fajar/subuh (negatif)
	Akurasi    *string  `json:"akurasi"`    // akurasi (lihat VisibilityAkurasi)
}
