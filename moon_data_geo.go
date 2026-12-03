package persistimes

// MoonDataGeo: port MoonDataGeo (persis_times/lib/src/model/moon/moon_data_geo.dart). Data geosentrik Bulan.
type MoonDataGeo struct {
	LongitudeTrue            float64 `json:"longitudeTrue"`
	LongitudeApparent        float64 `json:"longitudeApparent"`
	LatitudeTrue             float64 `json:"latitudeTrue"`
	LatitudeApparent         float64 `json:"latitudeApparent"`
	RightAscension           float64 `json:"rightAscension"`
	Declination              float64 `json:"declination"`
	DistanceAU               float64 `json:"distanceAU"`
	DistanceKm               float64 `json:"distanceKm"`
	DistanceER               float64 `json:"distanceER"`
	GreenwichHourAngle       float64 `json:"greenwichHourAngle"`
	LocalHourAngle           float64 `json:"localHourAngle"`
	HorizontalParallax       float64 `json:"horizontalParallax"`
	Semidiameter             float64 `json:"semidiameter"`
	Azimuth                  float64 `json:"azimuth"`
	Altitude                 float64 `json:"altitude"`
	PhaseAngle               float64 `json:"phaseAngle"`
	DiskIlluminationFraction float64 `json:"diskIlluminationFraction"`
	BrightLimbAngle          float64 `json:"brightLimbAngle"`
}
