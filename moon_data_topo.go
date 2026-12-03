package persistimes

// MoonDataTopo: port MoonDataTopo (persis_times/lib/src/model/moon/moon_data_topo.dart). Data toposentrik Bulan.
type MoonDataTopo struct {
	LongitudeApparent        float64 `json:"longitudeApparent"`
	LatitudeApparent         float64 `json:"latitudeApparent"`
	RightAscension           float64 `json:"rightAscension"`
	Declination              float64 `json:"declination"`
	GreenwichHourAngle       float64 `json:"greenwichHourAngle"`
	LocalHourAngle           float64 `json:"localHourAngle"`
	HorizontalParallax       float64 `json:"horizontalParallax"`
	Semidiameter             float64 `json:"semidiameter"`
	Azimuth                  float64 `json:"azimuth"`
	AltitudeAirlessUpper     float64 `json:"altitudeAirlessUpper"`
	AltitudeAirlessCenter    float64 `json:"altitudeAirlessCenter"`
	AltitudeAirlessLower     float64 `json:"altitudeAirlessLower"`
	AltitudeApparentUpper    float64 `json:"altitudeApparentUpper"`
	AltitudeApparentCenter   float64 `json:"altitudeApparentCenter"`
	AltitudeApparentLower    float64 `json:"altitudeApparentLower"`
	AltitudeObservedUpper    float64 `json:"altitudeObservedUpper"`
	AltitudeObservedCenter   float64 `json:"altitudeObservedCenter"`
	AltitudeObservedLower    float64 `json:"altitudeObservedLower"`
	PhaseAngle               float64 `json:"phaseAngle"`
	DiskIlluminationFraction float64 `json:"diskIlluminationFraction"`
	BrightLimbAngle          float64 `json:"brightLimbAngle"`
}
