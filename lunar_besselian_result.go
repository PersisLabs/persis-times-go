package persistimes

import "math"

// LunarBesselianResult: elemen Besselian gerhana Bulan (port LunarBesselianResult Dart). Setiap koefisien berisi 5
// suku polinom dalam jam terhadap t0.
type LunarBesselianResult struct {
	Jde    float64 `json:"jde"`
	DeltaT float64 `json:"deltaT"`
	T0     float64 `json:"t0"`

	X []float64 `json:"x"`
	Y []float64 `json:"y"`
	D []float64 `json:"d"`

	F1 []float64 `json:"f1"`
	F2 []float64 `json:"f2"`
	Sm []float64 `json:"sm"`

	Mu []float64 `json:"mu"`

	Hp []float64 `json:"hp"`
	Dm []float64 `json:"dm"`
}

// IsValid: valid bila koefisien x, y, f1, f2, sm masing-masing 5 dan jde/deltaT/t0 bukan NaN.
func (b *LunarBesselianResult) IsValid() bool {
	return len(b.X) == 5 &&
		len(b.Y) == 5 &&
		len(b.F1) == 5 &&
		len(b.F2) == 5 &&
		len(b.Sm) == 5 &&
		!math.IsNaN(b.Jde) &&
		!math.IsNaN(b.DeltaT) &&
		!math.IsNaN(b.T0)
}
