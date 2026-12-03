package persistimes

// VisibilityAkurasi: port tipe VisibilityAkurasi (extras/visibility-engine.ts): "Akurasi Sedang" = Meeus
// (SunCalculator/MoonCalculator, cepat); lainnya = VSOP87/ELPMPP02. API menerima string.
type VisibilityAkurasi string

const (
	VisibilityAkurasiSedang VisibilityAkurasi = "Akurasi Sedang"
	VisibilityAkurasiTinggi VisibilityAkurasi = "Akurasi Tinggi"
)
