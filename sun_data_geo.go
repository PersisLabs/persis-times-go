package persistimes

// SunDataGeo: port SunDataGeo (persis_times/lib/src/model/sun/sun_data_geo.dart). Data geosentrik Matahari.
type SunDataGeo struct {
	LongitudeTrue                 float64 `json:"longitudeTrue"`
	LongitudeApparent             float64 `json:"longitudeApparent"`
	LatitudeTrue                  float64 `json:"latitudeTrue"`
	LatitudeApparent              float64 `json:"latitudeApparent"`
	RightAscension                float64 `json:"rightAscension"`
	Declination                   float64 `json:"declination"`
	GreenwichApparentSiderealTime float64 `json:"greenwichApparentSiderealTime"`
	LocalApparentSiderealTime     float64 `json:"localApparentSiderealTime"`
	GreenwichHourAngle            float64 `json:"greenwichHourAngle"`
	LocalHourAngle                float64 `json:"localHourAngle"`
	Azimuth                       float64 `json:"azimuth"`
	Altitude                      float64 `json:"altitude"`
	DistanceAU                    float64 `json:"distanceAU"`
	DistanceKm                    float64 `json:"distanceKm"`
	DistanceER                    float64 `json:"distanceER"`
	Semidiameter                  float64 `json:"semidiameter"`
	HorizontalParallax            float64 `json:"horizontalParallax"`
}
