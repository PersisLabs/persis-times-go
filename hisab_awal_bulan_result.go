package persistimes

// HisabAwalBulanResult: port HisabAwalBulanResult
// (persis_times/lib/src/model/awal_bulan/hisab_awal_bulan_result.dart). MoonsetJD nil bila Bulan tidak terbenam
// (moonTransitRiseSet = 0).
type HisabAwalBulanResult struct {
	Jd                float64      `json:"jd"`
	DeltaT            float64      `json:"deltaT"`
	GeojdIjtimak      float64      `json:"geojdIjtimak"`
	TopojdIjtimak     float64      `json:"topojdIjtimak"`
	SunsetJD          float64      `json:"sunsetJD"`
	MoonsetJD         *float64     `json:"moonsetJD"`
	ImkanMabimsStatus float64      `json:"imkanMabimsStatus"`
	ImkanTurkiStatus  float64      `json:"imkanTurkiStatus"`
	WujudHilalStatus  float64      `json:"wujudHilalStatus"`
	SunGeo            SunDataGeo   `json:"sunGeo"`
	SunTopo           SunDataTopo  `json:"sunTopo"`
	MoonGeo           MoonDataGeo  `json:"moonGeo"`
	MoonTopo          MoonDataTopo `json:"moonTopo"`
	Hilal             HilalData    `json:"hilal"`
}
