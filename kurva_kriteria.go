package persistimes

// KurvaKriteria: port KurvaKriteria (extras/kurva-visib.ts): definisi kurva kriteria (tanpa atribut warna/gaya).
type KurvaKriteria struct {
	ID         string   `json:"id"`
	Label      string   `json:"label"`
	ShortLabel string   `json:"shortLabel"`
	AltMari    *float64 `json:"altMari"`  // syarat tinggi (sumbu tinggi mar'i); nil = tanpa syarat tinggi
	Elong      float64  `json:"elong"`    // syarat elongasi
	GeoElong   bool     `json:"geoElong"` // true: elongasi geosentris
}
