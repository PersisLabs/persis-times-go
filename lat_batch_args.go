package persistimes

// LatBatchArgs: port LatBatchArgs (extras/visibility-engine.ts): argumen VisibilityEngine.ProcessLatBatch.
type LatBatchArgs struct {
	TglM         int     `json:"tglM"`         // tanggal Masehi
	BlnM         int     `json:"blnM"`         // bulan Masehi
	ThnM         int     `json:"thnM"`         // tahun Masehi
	BlnH         int     `json:"blnH"`         // bulan Hijriah
	ThnH         int     `json:"thnH"`         // tahun Hijriah
	JdIjtimakGeo float64 `json:"jdIjtimakGeo"` // JD ijtimak geosentris
	// Method: metode (lihat VisibilityMethod); nilai lain (termasuk "", = null Java) → tanpa zona.
	Method  string    `json:"method"`
	Akurasi *string   `json:"akurasi"` // akurasi (nil → "Akurasi Sedang")
	LatList []float64 `json:"latList"` // daftar lintang
}
