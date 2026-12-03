package persistimes

// SunDataTopo: port SunDataTopo (persis_times/lib/src/model/sun/sun_data_topo.dart). Data toposentrik Matahari.
type SunDataTopo struct {
	LongitudeApparent      float64 `json:"longitudeApparent"`
	LatitudeApparent       float64 `json:"latitudeApparent"`
	RightAscension         float64 `json:"rightAscension"`
	Declination            float64 `json:"declination"`
	Azimuth                float64 `json:"azimuth"`
	AltitudeAirlessUpper   float64 `json:"altitudeAirlessUpper"`
	AltitudeAirlessCenter  float64 `json:"altitudeAirlessCenter"`
	AltitudeAirlessLower   float64 `json:"altitudeAirlessLower"`
	AltitudeApparentUpper  float64 `json:"altitudeApparentUpper"`
	AltitudeApparentCenter float64 `json:"altitudeApparentCenter"`
	AltitudeApparentLower  float64 `json:"altitudeApparentLower"`
	// CATATAN: ejaan "Observered" dipertahankan sesuai Dart.
	AltitudeObserveredUpper  float64 `json:"altitudeObserveredUpper"`
	AltitudeObserveredCenter float64 `json:"altitudeObserveredCenter"`
	AltitudeObserveredLower  float64 `json:"altitudeObserveredLower"`
	Semidiameter             float64 `json:"semidiameter"`
	GreenwichHourAngle       float64 `json:"greenwichHourAngle"`
	LocalHourAngle           float64 `json:"localHourAngle"`
}
