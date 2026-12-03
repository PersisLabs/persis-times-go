package persistimes

// MoonLike: port interface MoonLike (extras/visibility-engine.ts): kontrak minimum objek Bulan. Dipenuhi langsung
// oleh *MoonCalculator (Meeus) dan *MoonFunction (ELPMPP02); adaptor Java MoonLike.of tidak diperlukan di Go.
type MoonLike interface {
	MoonTopocentricAltitude(jd, deltaT, gLon, gLat, elev, pres, temp float64, opt string) float64
	MoonGeocentricAltitude(jd, deltaT, gLon, gLat float64) float64
	MoonTopocentricAzimuth(jd, deltaT, gLon, gLat, elev float64) float64
	MoonSunGeocentricElongation(jd, deltaT float64) float64
	MoonSunTopocentricElongation(jd, deltaT, gLon, gLat, elev float64) float64
	MoonTopocentricSemidiameter(jd, deltaT, gLon, gLat, elev float64) float64
	TopocentricConjunction(hijriMonth, hijriYear int, deltaT, gLon, gLat, elev float64, optR string) float64
}

var (
	_ MoonLike = (*MoonCalculator)(nil)
	_ MoonLike = (*MoonFunction)(nil)
)
