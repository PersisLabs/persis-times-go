package persistimes

// SunLike: port interface SunLike (extras/visibility-engine.ts): kontrak minimum objek Matahari. Dipenuhi langsung
// oleh *SunCalculator (Meeus) dan *SunFunction (VSOP87); adaptor Java SunLike.of tidak diperlukan di Go.
type SunLike interface {
	SunGeocentricDeclination(jd, deltaT float64) float64
	SunGeocentricSemidiameter(jd, deltaT float64) float64
	EquationOfTime(jd, deltaT float64) float64
	SunGeocentricAltitude(jd, deltaT, gLon, gLat float64) float64
	SunTopocentricAzimuth(jd, deltaT, gLon, gLat, elev float64) float64
	SunTopocentricAltitude(jd, deltaT, gLon, gLat, elev, pres, temp float64, opt string) float64
}

var (
	_ SunLike = (*SunCalculator)(nil)
	_ SunLike = (*SunFunction)(nil)
)
