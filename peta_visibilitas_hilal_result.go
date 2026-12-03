package persistimes

// PetaVisibilitasHilalResult: port PetaVisibilitasHilalResult
// (persis_times/lib/src/model/awal_bulan/peta_visibilitas_hilal_result.dart).
type PetaVisibilitasHilalResult struct {
	GeojdIjtimak float64 `json:"geojdIjtimak"`
	SunsetJD     float64 `json:"sunsetJD"`
	// Parameter dasar
	ElongGeo                  float64 `json:"elongGeo"`
	Elongasi                  float64 `json:"elongasi"`
	Arcv                      float64 `json:"arcv"`
	Daz                       float64 `json:"daz"`
	CrescentWidth             float64 `json:"crescentWidth"`
	MoonAltitude              float64 `json:"moonAltitude"`
	MoonTopoAltitudeObsCenter float64 `json:"moonTopoAltitudeObsCenter"`
	MoonGeoAltitude           float64 `json:"moonGeoAltitude"`
	MoonLowerLimbAltitude     float64 `json:"moonLowerLimbAltitude"`
	// Kriteria Odeh
	QOdeh    float64 `json:"qOdeh"`
	ZonaOdeh string  `json:"zonaOdeh"`
	// Kriteria Yallop
	WPrime     float64 `json:"wPrime"`
	QYallop    float64 `json:"qYallop"`
	ZonaYallop string  `json:"zonaYallop"`
	// Kriteria SAAO
	Dalt1      float64 `json:"dalt1"`
	Dalt2      float64 `json:"dalt2"`
	SaaoStatus string  `json:"saaoStatus"`
	// Kriteria Maunder
	MaunderMinimum float64 `json:"maunderMinimum"`
	MaunderVisible bool    `json:"maunderVisible"`
	// Kriteria Bruin
	BruinMinimum float64 `json:"bruinMinimum"`
	BruinVisible bool    `json:"bruinVisible"`
	// Kriteria IR MABIMS
	MabimsVisible bool   `json:"mabimsVisible"`
	MabimsStatus  string `json:"mabimsStatus"`
	// Kriteria Turki/KHGT
	TurkiVisible bool   `json:"turkiVisible"`
	TurkiStatus  string `json:"turkiStatus"`
}
