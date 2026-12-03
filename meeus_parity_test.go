package persistimes

import "testing"

// Paritas NutationCalculator, SunCalculator, MoonCalculator (Meeus) dengan Dart (fixture meeus).
func TestMeeusParity(t *testing.T) {
	var nt NutationCalculator
	var sn SunCalculator
	var mn MoonCalculator
	runParity(t, "meeus", func(fn string, a args) (any, error) {
		switch fn {
		// ── NutationCalculator ─────────────────────────────────────────
		case "nt.nutationInLongitude":
			return nt.NutationInLongitude(a.D(0)), nil
		case "nt.nutationInObliquity":
			return nt.NutationInObliquity(a.D(0)), nil
		case "nt.meanObliquityOfEcliptic":
			return nt.MeanObliquityOfEcliptic(a.D(0)), nil
		case "nt.obliquityOfEcliptic":
			return nt.ObliquityOfEcliptic(a.D(0)), nil

		// ── SunCalculator ──────────────────────────────────────────────
		case "sn.earthHeliocentricLongitude":
			return sn.EarthHeliocentricLongitude(a.D(0)), nil
		case "sn.earthHeliocentricLatitude":
			return sn.EarthHeliocentricLatitude(a.D(0)), nil
		case "sn.earthRadiusVector":
			return sn.EarthRadiusVector(a.D(0)), nil
		case "sn.sunGeocentricLongitude":
			return sn.SunGeocentricLongitude(a.D(0), a.D(1), a.S(2)), nil
		case "sn.sunGeocentricLatitude":
			return sn.SunGeocentricLatitude(a.D(0), a.D(1), a.S(2)), nil
		case "sn.sunGeocentricDistance":
			// Parameter bernama Dart `{String optResult}` → satu fungsi (jd, optResult).
			return sn.SunGeocentricDistance(a.D(0), a.S(1)), nil
		case "sn.sunGeocentricRightAscension":
			return sn.SunGeocentricRightAscension(a.D(0), a.D(1)), nil
		case "sn.sunGeocentricDeclination":
			return sn.SunGeocentricDeclination(a.D(0), a.D(1)), nil
		case "sn.greenwichMeanSiderialTime":
			return sn.GreenwichMeanSiderialTime(a.D(0)), nil
		case "sn.greenwichApparentSiderialTime":
			return sn.GreenwichApparentSiderialTime(a.D(0), a.D(1)), nil
		case "sn.localApparentSiderialTime":
			return sn.LocalApparentSiderialTime(a.D(0), a.D(1), a.D(2)), nil
		case "sn.sunGeocentricGreenwichHourAngle":
			return sn.SunGeocentricGreenwichHourAngle(a.D(0), a.D(1)), nil
		case "sn.sunGeocentricLocalHourAngle":
			return sn.SunGeocentricLocalHourAngle(a.D(0), a.D(1), a.D(2)), nil
		case "sn.sunGeocentricAzimuth":
			return sn.SunGeocentricAzimuth(a.D(0), a.D(1), a.D(2), a.D(3)), nil
		case "sn.sunGeocentricAltitude":
			return sn.SunGeocentricAltitude(a.D(0), a.D(1), a.D(2), a.D(3)), nil
		case "sn.sunGeocentricSemidiameter":
			return sn.SunGeocentricSemidiameter(a.D(0), a.D(1)), nil
		case "sn.sunEquatorialHorizontalParallax":
			return sn.SunEquatorialHorizontalParallax(a.D(0), a.D(1)), nil
		case "sn.termU":
			return sn.TermU(a.D(0)), nil
		case "sn.termX":
			return sn.TermX(a.D(0), a.D(1)), nil
		case "sn.termY":
			return sn.TermY(a.D(0), a.D(1)), nil
		case "sn.termN":
			return sn.TermN(a.D(0), a.D(1), a.D(2), a.D(3), a.D(4)), nil
		case "sn.parallaxInTheSunRightAscension":
			return sn.ParallaxInTheSunRightAscension(a.D(0), a.D(1), a.D(2), a.D(3), a.D(4)), nil
		case "sn.parallaxInTheSunAltitude":
			return sn.ParallaxInTheSunAltitude(a.D(0), a.D(1), a.D(2), a.D(3), a.D(4)), nil
		case "sn.atmosphericRefractionFromAirlessAltitude":
			return sn.AtmosphericRefractionFromAirlessAltitude(a.D(0), a.D(1), a.D(2)), nil
		case "sn.sunTopocentricLongitude":
			return sn.SunTopocentricLongitude(a.D(0), a.D(1), a.D(2), a.D(3), a.D(4)), nil
		case "sn.sunTopocentricLatitude":
			return sn.SunTopocentricLatitude(a.D(0), a.D(1), a.D(2), a.D(3), a.D(4)), nil
		case "sn.sunTopocentricRightAscension":
			return sn.SunTopocentricRightAscension(a.D(0), a.D(1), a.D(2), a.D(3), a.D(4)), nil
		case "sn.sunTopocentricDeclination":
			return sn.SunTopocentricDeclination(a.D(0), a.D(1), a.D(2), a.D(3), a.D(4)), nil
		case "sn.sunTopocentricGreenwichHourAngle":
			return sn.SunTopocentricGreenwichHourAngle(a.D(0), a.D(1), a.D(2), a.D(3), a.D(4)), nil
		case "sn.sunTopocentricLocalHourAngel":
			return sn.SunTopocentricLocalHourAngel(a.D(0), a.D(1), a.D(2), a.D(3), a.D(4)), nil
		case "sn.sunTopocentricAzimuth":
			return sn.SunTopocentricAzimuth(a.D(0), a.D(1), a.D(2), a.D(3), a.D(4)), nil
		case "sn.sunTopocentricAltitude":
			return sn.SunTopocentricAltitude(a.D(0), a.D(1), a.D(2), a.D(3), a.D(4), a.D(5), a.D(6), a.S(7)), nil
		case "sn.sunTopocentricSemidiameter":
			return sn.SunTopocentricSemidiameter(a.D(0), a.D(1), a.D(2), a.D(3), a.D(4)), nil
		case "sn.equationOfTime":
			return sn.EquationOfTime(a.D(0), a.D(1)), nil
		case "sn.jdGhurubSyams":
			return sn.JdGhurubSyams(a.D(0), a.D(1), a.D(2), a.D(3), a.D(4)), nil
		case "sn.jdGhurubSyams2":
			return sn.JdGhurubSyams2(a.D(0), a.D(1), a.D(2), a.D(3), a.D(4)), nil

		// ── MoonCalculator ─────────────────────────────────────────────
		case "mn.moonGeocentricLongitude":
			return mn.MoonGeocentricLongitude(a.D(0), a.D(1), a.S(2)), nil
		case "mn.moonGeocentricLatitude":
			return mn.MoonGeocentricLatitude(a.D(0), a.D(1), a.S(2)), nil
		case "mn.moonGeocentricDistance":
			// Parameter bernama Dart `{String optResult}` → satu fungsi (jd, optResult).
			return mn.MoonGeocentricDistance(a.D(0), a.S(1)), nil
		case "mn.moonGeocentricRightAscension":
			return mn.MoonGeocentricRightAscension(a.D(0), a.D(1)), nil
		case "mn.moonGeocentricDeclination":
			return mn.MoonGeocentricDeclination(a.D(0), a.D(1)), nil
		case "mn.moonGeocentricGreenwichHourAngle":
			return mn.MoonGeocentricGreenwichHourAngle(a.D(0), a.D(1)), nil
		case "mn.moonGeocentricLocalHourAngel":
			return mn.MoonGeocentricLocalHourAngel(a.D(0), a.D(1), a.D(2)), nil
		case "mn.moonGeocentricAzimuth":
			return mn.MoonGeocentricAzimuth(a.D(0), a.D(1), a.D(2), a.D(3)), nil
		case "mn.moonGeocentricAltitude":
			return mn.MoonGeocentricAltitude(a.D(0), a.D(1), a.D(2), a.D(3)), nil
		case "mn.moonEquatorialHorizontalParallax":
			return mn.MoonEquatorialHorizontalParallax(a.D(0), a.D(1)), nil
		case "mn.moonGeocentricSemidiameter":
			return mn.MoonGeocentricSemidiameter(a.D(0), a.D(1)), nil
		case "mn.moonSunGeocentricElongation":
			return mn.MoonSunGeocentricElongation(a.D(0), a.D(1)), nil
		case "mn.moonGeocentricPhaseAngle":
			return mn.MoonGeocentricPhaseAngle(a.D(0), a.D(1)), nil
		case "mn.moonGeocentricDiskIlluminatedFraction":
			return mn.MoonGeocentricDiskIlluminatedFraction(a.D(0), a.D(1)), nil
		case "mn.moonGeocentricBrightLimbAngle":
			return mn.MoonGeocentricBrightLimbAngle(a.D(0), a.D(1)), nil
		case "mn.termN":
			return mn.TermN(a.D(0), a.D(1), a.D(2), a.D(3), a.D(4)), nil
		case "mn.parallaxInTheMoonRightAscension":
			return mn.ParallaxInTheMoonRightAscension(a.D(0), a.D(1), a.D(2), a.D(3), a.D(4)), nil
		case "mn.atmosphericRefractionFromApparentAltitude":
			return mn.AtmosphericRefractionFromApparentAltitude(a.D(0), a.D(1), a.D(2)), nil
		case "mn.parallaxInTheMoonAltitude":
			return mn.ParallaxInTheMoonAltitude(a.D(0), a.D(1), a.D(2), a.D(3), a.D(4)), nil
		case "mn.moonTopocentricLongitude":
			return mn.MoonTopocentricLongitude(a.D(0), a.D(1), a.D(2), a.D(3), a.D(4)), nil
		case "mn.moonTopocentricLatitude":
			return mn.MoonTopocentricLatitude(a.D(0), a.D(1), a.D(2), a.D(3), a.D(4)), nil
		case "mn.moonTopocentricRightAscension":
			return mn.MoonTopocentricRightAscension(a.D(0), a.D(1), a.D(2), a.D(3), a.D(4)), nil
		case "mn.moonTopocentricDeclination":
			return mn.MoonTopocentricDeclination(a.D(0), a.D(1), a.D(2), a.D(3), a.D(4)), nil
		case "mn.moonTopocentricGreenwichHourAngle":
			return mn.MoonTopocentricGreenwichHourAngle(a.D(0), a.D(1), a.D(2), a.D(3), a.D(4)), nil
		case "mn.moonTopocentricLocalHourAngel":
			return mn.MoonTopocentricLocalHourAngel(a.D(0), a.D(1), a.D(2), a.D(3), a.D(4)), nil
		case "mn.moonTopocentricSemidiameter":
			return mn.MoonTopocentricSemidiameter(a.D(0), a.D(1), a.D(2), a.D(3), a.D(4)), nil
		case "mn.moonTopocentricAzimuth":
			return mn.MoonTopocentricAzimuth(a.D(0), a.D(1), a.D(2), a.D(3), a.D(4)), nil
		case "mn.moonTopocentricAltitude":
			return mn.MoonTopocentricAltitude(a.D(0), a.D(1), a.D(2), a.D(3), a.D(4), a.D(5), a.D(6), a.S(7)), nil
		case "mn.moonSunTopocentricElongation":
			return mn.MoonSunTopocentricElongation(a.D(0), a.D(1), a.D(2), a.D(3), a.D(4)), nil
		case "mn.moonTopocentricPhaseAngle":
			return mn.MoonTopocentricPhaseAngle(a.D(0), a.D(1), a.D(2), a.D(3), a.D(4)), nil
		case "mn.moonTopocentricDiskIlluminatedFraction":
			return mn.MoonTopocentricDiskIlluminatedFraction(a.D(0), a.D(1), a.D(2), a.D(3), a.D(4)), nil
		case "mn.moonTopocentricBrightLimbAngle":
			return mn.MoonTopocentricBrightLimbAngle(a.D(0), a.D(1), a.D(2), a.D(3), a.D(4)), nil
		case "mn.moonPhasesModified":
			return mn.MoonPhasesModified(a.I(0), a.I(1), a.I(2)), nil
		case "mn.jdeEclipseModified":
			return mn.JdeEclipseModified(a.I(0), a.I(1), a.I(2)), nil
		case "mn.moonPhasesModifiedJD":
			return mn.MoonPhasesModifiedJD(a.D(0), a.I(1)), nil
		case "mn.geocentricConjunction":
			return mn.GeocentricConjunction(a.I(0), a.I(1), a.D(2), a.S(3)), nil
		case "mn.topocentricConjunction":
			return mn.TopocentricConjunction(a.I(0), a.I(1), a.D(2), a.D(3), a.D(4), a.D(5), a.S(6)), nil
		case "mn.moonTransitRiseSet":
			return mn.MoonTransitRiseSet(a.I(0), a.I(1), a.I(2), a.D(3), a.D(4), a.D(5), a.D(6), a.S(7), a.I(8)), nil
		}
		return nil, errUnknownFn(fn)
	})
}
