package persistimes

// SolarBesselianResult: port SolarBesselianResult (persis_times/lib/src/model/solar_eclipse/solar_besselian_result.dart).
// Elemen Besselian gerhana Matahari: koefisien polinom derajat 4 (indeks 0..4) terhadap t (jam dari t0).
// Semua field boleh nil (nilai nol = konstruktor TS tanpa opsi).
type SolarBesselianResult struct {
	Jde    *float64 `json:"jde"`
	DeltaT *float64 `json:"deltaT"`
	T0     *float64 `json:"t0"`

	X  []float64 `json:"x"`
	Y  []float64 `json:"y"`
	D  []float64 `json:"d"`
	Mu []float64 `json:"mu"`
	L1 []float64 `json:"l1"`
	L2 []float64 `json:"l2"`

	Tanf1 *float64 `json:"tanf1"`
	Tanf2 *float64 `json:"tanf2"`
}

// IsValid: valid bila Jde dan semua koefisien (X, Y, D, Mu, L1, L2) tidak nil.
func (b *SolarBesselianResult) IsValid() bool {
	return b.Jde != nil &&
		b.X != nil &&
		b.Y != nil &&
		b.D != nil &&
		b.Mu != nil &&
		b.L1 != nil &&
		b.L2 != nil
}
