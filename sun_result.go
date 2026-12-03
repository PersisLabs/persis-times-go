package persistimes

// SunResult: port SunResult (persis_times/lib/src/model/sun/sun_result.dart). Hasil SunService.calculate.
type SunResult struct {
	Jd     float64 `json:"jd"`
	DeltaT float64 `json:"deltaT"`
	// ── GEOSENTRIK ──
	GeoLongitudeTrue              float64 `json:"geoLongitudeTrue"`
	GeoLongitudeApparent          float64 `json:"geoLongitudeApparent"`
	GeoLatitudeTrue               float64 `json:"geoLatitudeTrue"`
	GeoLatitudeApparent           float64 `json:"geoLatitudeApparent"`
	GeoDistanceKm                 float64 `json:"geoDistanceKm"`
	GeoDistanceAu                 float64 `json:"geoDistanceAu"`
	GeoDistanceEr                 float64 `json:"geoDistanceEr"`
	GeoRightAscensionApparent     float64 `json:"geoRightAscensionApparent"`
	GeoDeclinationApparent        float64 `json:"geoDeclinationApparent"`
	GeoGreenwichHourAngleApparent float64 `json:"geoGreenwichHourAngleApparent"`
	GeoLocalHourAngleApparent     float64 `json:"geoLocalHourAngleApparent"`
	GeoAzimuthApparent            float64 `json:"geoAzimuthApparent"`
	GeoAltitudeApparent           float64 `json:"geoAltitudeApparent"`
	GeoHorizontalParallax         float64 `json:"geoHorizontalParallax"`
	GeoSemidiameter               float64 `json:"geoSemidiameter"`
	EquationOfTime                float64 `json:"equationOfTime"`
	// ── TOPOSENTRIK ──
	TopoLongitudeApparent          float64 `json:"topoLongitudeApparent"`
	TopoLatitudeApparent           float64 `json:"topoLatitudeApparent"`
	TopoRightAscensionApparent     float64 `json:"topoRightAscensionApparent"`
	TopoDeclinationApparent        float64 `json:"topoDeclinationApparent"`
	TopoGreenwichHourAngleApparent float64 `json:"topoGreenwichHourAngleApparent"`
	TopoLocalHourAngleApparent     float64 `json:"topoLocalHourAngleApparent"`
	TopoSemidiameterApparent       float64 `json:"topoSemidiameterApparent"`
	TopoAzimuthApparent            float64 `json:"topoAzimuthApparent"`
	// Tinggi toposentrik tanpa atmosfer
	TopoAltitudeUpperAirless  float64 `json:"topoAltitudeUpperAirless"`
	TopoAltitudeCenterAirless float64 `json:"topoAltitudeCenterAirless"`
	TopoAltitudeLowerAirless  float64 `json:"topoAltitudeLowerAirless"`
	// Tinggi toposentrik apparent
	TopoAltitudeUpperApparent  float64 `json:"topoAltitudeUpperApparent"`
	TopoAltitudeCenterApparent float64 `json:"topoAltitudeCenterApparent"`
	TopoAltitudeLowerApparent  float64 `json:"topoAltitudeLowerApparent"`
	// Tinggi toposentrik observed
	TopoAltitudeUpperObserved  float64 `json:"topoAltitudeUpperObserved"`
	TopoAltitudeCenterObserved float64 `json:"topoAltitudeCenterObserved"`
	TopoAltitudeLowerObserved  float64 `json:"topoAltitudeLowerObserved"`
}
