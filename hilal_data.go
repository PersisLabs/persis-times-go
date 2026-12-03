package persistimes

// HilalData: port HilalData (persis_times/lib/src/model/awal_bulan/hilal_data.dart). Parameter hilal saat ghurub.
// Status kriteria: 1.0 = memenuhi, 2.0 = tidak. BestTime nil bila Bulan tidak terbenam.
type HilalData struct {
	ElongationGeo        float64  `json:"elongationGeo"`
	ElongationTopo       float64  `json:"elongationTopo"`
	CrescentWidthGeo     float64  `json:"crescentWidthGeo"`
	CrescentWidthTopo    float64  `json:"crescentWidthTopo"`
	RelativeAltitudeGeo  float64  `json:"relativeAltitudeGeo"`
	RelativeAltitudeTopo float64  `json:"relativeAltitudeTopo"`
	QOdeh                float64  `json:"qOdeh"`
	BestTime             *float64 `json:"bestTime"`
	ImkanMabimsStatus    float64  `json:"imkanMabimsStatus"`
	ImkanTurkiStatus     float64  `json:"imkanTurkiStatus"`
	WujudHilalStatus     float64  `json:"wujudHilalStatus"`
}
