package persistimes

// SunsetValues: port SunsetValues (extras/visibility-engine.ts): semua nilai astronomis saat ghurub yang dipakai
// kriteria.
type SunsetValues struct {
	MoonAltTopo float64 `json:"moonAltTopo"` // tinggi toposentris pusat Bulan tanpa refraksi (htc)
	MoonAltMari float64 `json:"moonAltMari"` // tinggi mar'i (observed) Bulan (htoc)
	MoonAltGeo  float64 `json:"moonAltGeo"`  // tinggi geosentris Bulan
	SunAltTopo  float64 `json:"sunAltTopo"`  // tinggi toposentris Matahari
	Arcv        float64 `json:"arcv"`        // ARCV Odeh (toposentris) = moonAltTopo + |sunAltTopo|
	ArcvGeo     float64 `json:"arcvGeo"`     // ARCV Yallop (geosentris) = moonAltGeo − sunAltGeo
	Daz         float64 `json:"daz"`         // |Az Bulan − Az Matahari| toposentris
	EloGeo      float64 `json:"eloGeo"`      // elongasi geosentris (ARCL Yallop)
	W           float64 `json:"w"`           // W Odeh (menit busur): SD_topo × (1 − cos ARCL_topo) × 60
	WYallop     float64 `json:"wYallop"`     // W' Yallop: SD_topo × (1 − cos ARCL_geo) × 60
}
