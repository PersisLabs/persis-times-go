package persistimes

// TitikPeta: port TitikPeta (extras/gerhana-bulan-peta.ts): titik peta (derajat). Juga dipakai untuk
// VisibilityResult.FirstVisibleCoord.
type TitikPeta struct {
	Lat float64 `json:"lat"` // lintang
	Lon float64 `json:"lon"` // bujur
}
