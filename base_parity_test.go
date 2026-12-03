package persistimes

import "testing"

// Paritas JulianDay, DynamicalTime, MathFunction dengan Dart (fixture base).
func TestBaseParity(t *testing.T) {
	var jd JulianDay
	var dt DynamicalTime
	var mf MathFunction
	runParity(t, "base", func(fn string, a args) (any, error) {
		switch fn {
		case "kmjd":
			return jd.Kmjd(a.D(0), a.D(1), a.D(2), a.D(3), a.D(4)), nil
		case "jdkm":
			return jd.Jdkm(a.D(0), a.D(1), a.S(2)), nil
		case "deltaT":
			return dt.DeltaT(a.D(0)), nil
		case "deltaT2":
			return dt.DeltaT2(a.D(0)), nil
		case "jdkh":
			return jd.Jdkh(a.D(0), a.D(1), a.D(2), a.D(3), a.S(4)), nil
		case "khcjdn":
			return jd.Khcjdn(a.D(0), a.D(1), a.D(2), a.D(3), a.D(4)), nil
		case "cjdnkh":
			return jd.Cjdnkh(a.D(0), 2, 2, a.S(1)), nil
		case "dhhms":
			return mf.Dhhms(a.D(0), a.S(1), a.I(2), a.S(3)), nil
		case "dhhm":
			return mf.Dhhm(a.D(0), a.S(1), a.I(2), a.S(3)), nil
		case "dddms":
			return mf.Dddms(a.D(0), a.S(1), a.In(2), a.S(3)), nil
		case "dddms2":
			return mf.Dddms2(a.D(0), a.S(1), a.I(2), a.S(3)), nil
		case "roundTo":
			return mf.RoundTo(a.D(0), a.D(1)), nil
		case "mod":
			return mf.Mod(a.D(0), a.D(1)), nil
		case "trunc":
			return mf.Trunc(a.D(0), a.D(1)), nil
		case "roundUp":
			return mf.RoundUp(a.D(0), a.D(1)), nil
		case "interp5":
			return mf.Interp5(a.D(0), a.D(1), a.D(2), a.D(3), a.D(4), a.I(5)), nil
		case "interp5Angle":
			return mf.Interp5Angle(a.D(0), a.D(1), a.D(2), a.D(3), a.D(4), a.I(5)), nil
		}
		return nil, errUnknownFn(fn)
	})
}
