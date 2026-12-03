package persistimes

// KurvaRefs: port KurvaRefs (extras/kurva-visib.ts): nilai acuan diagram (rata-rata lokasi).
type KurvaRefs struct {
	SunAlt  float64 `json:"sunAlt"`  // tinggi hakiki Matahari
	SunMari float64 `json:"sunMari"` // tinggi mar'i Matahari
	Delta   float64 `json:"delta"`   // paralaks tinggi Bulan
	MoonSd  float64 `json:"moonSd"`  // semidiameter Bulan
	SunSd   float64 `json:"sunSd"`   // semidiameter Matahari
}
