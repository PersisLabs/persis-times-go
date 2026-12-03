package persistimes

import (
	"fmt"
	"testing"
)

// Paritas LunarEclipseService dengan Dart (fixture lunar). Serialisasi eksplisit, cermin dari LunarParityTest Java
// (test/lunar.test.ts dan generator/bin/gen_lunar.dart di repo persis-times-fixtures).
func TestLunarParity(t *testing.T) {
	// Semua helper berupa closure lokal supaya tidak menambah identifier tingkat paket.
	serBody := func(b *EclipseEphemerisBody) any {
		if b == nil {
			return nil
		}
		return map[string]any{"ra": b.Ra, "dec": b.Dec, "sd": b.Sd, "hp": b.Hp}
	}

	serBessel := func(b *LunarBesselianResult) any {
		if b == nil {
			return nil
		}
		return map[string]any{
			"jde": b.Jde, "deltaT": b.DeltaT, "t0": b.T0,
			"x": b.X, "y": b.Y, "d": b.D,
			"f1": b.F1, "f2": b.F2, "sm": b.Sm,
			"mu": b.Mu, "hp": b.Hp, "dm": b.Dm,
			"isValid": b.IsValid(),
		}
	}

	// Kunci angka NUM_GLOBAL (urutan sama dengan TS).
	putGlobalNums := func(m map[string]any, p1, u1, u2, mx, u3, u4, p4, durP, durU, durT, magP, magU, radP,
		radU *float64) {
		m["p1"] = p1
		m["u1"] = u1
		m["u2"] = u2
		m["mx"] = mx
		m["u3"] = u3
		m["u4"] = u4
		m["p4"] = p4
		m["durasiPenumbral"] = durP
		m["durasiUmbral"] = durU
		m["durasiTotal"] = durT
		m["magnitudePenumbral"] = magP
		m["magnitudeUmbral"] = magU
		m["radiusPenumbral"] = radP
		m["radiusUmbral"] = radU
	}

	// Sisa kunci NUM_LOCAL setelah NUM_GLOBAL.
	putLocalNums := func(m map[string]any, azm, alt []*float64, deltaT *float64) {
		suffix := []string{"P1", "U1", "U2", "Mx", "U3", "U4", "P4"}
		for i, s := range suffix {
			m["azm"+s] = azm[i]
		}
		for i, s := range suffix {
			m["alt"+s] = alt[i]
		}
		m["deltaT"] = deltaT
	}

	serGlobal := func(r *LunarEclipseGlobalResult) any {
		if r == nil {
			return nil
		}
		m := map[string]any{"isValid": r.IsValid}
		putGlobalNums(m, r.P1, r.U1, r.U2, r.Mx, r.U3, r.U4, r.P4, r.DurasiPenumbral, r.DurasiUmbral,
			r.DurasiTotal, r.MagnitudePenumbral, r.MagnitudeUmbral, r.RadiusPenumbral, r.RadiusUmbral)
		m["besselian"] = serBessel(r.Besselian)
		m["sun"] = serBody(r.Sun)
		m["moon"] = serBody(r.Moon)
		m["jenis"] = r.Jenis
		return m
	}

	serLocal := func(r *LunarEclipseLocalResult) any {
		if r == nil {
			return nil
		}
		m := map[string]any{"isValid": r.IsValid, "ada": r.Ada}
		putGlobalNums(m, r.P1, r.U1, r.U2, r.Mx, r.U3, r.U4, r.P4, r.DurasiPenumbral, r.DurasiUmbral,
			r.DurasiTotal, r.MagnitudePenumbral, r.MagnitudeUmbral, r.RadiusPenumbral, r.RadiusUmbral)
		putLocalNums(m,
			[]*float64{r.AzmP1, r.AzmU1, r.AzmU2, r.AzmMx, r.AzmU3, r.AzmU4, r.AzmP4},
			[]*float64{r.AltP1, r.AltU1, r.AltU2, r.AltMx, r.AltU3, r.AltU4, r.AltP4},
			r.DeltaT)
		var jde any
		if r.Besselian != nil {
			jde = r.Besselian.Jde
		}
		m["besselian"] = map[string]any{"jde": jde}
		m["sun"] = serBody(r.Sun)
		m["moon"] = serBody(r.Moon)
		m["jenis"] = r.Jenis
		return m
	}

	serGlobalSummary := func(r LunarEclipseGlobalSummary) any {
		return map[string]any{
			"tahunHijri":      r.TahunHijri,
			"bulanHijri":      r.BulanHijri,
			"p1":              r.P1,
			"u1":              r.U1,
			"u2":              r.U2,
			"mx":              r.Mx,
			"u3":              r.U3,
			"u4":              r.U4,
			"p4":              r.P4,
			"durasiPenumbral": r.DurasiPenumbral,
			"durasiUmbral":    r.DurasiUmbral,
			"durasiTotal":     r.DurasiTotal,
			"besselian":       serBessel(r.Besselian),
			"sun":             serBody(r.Sun),
			"moon":            serBody(r.Moon),
			"jenis":           r.Jenis,
		}
	}

	serLocalSummary := func(r LunarEclipseLocalSummary) any {
		m := map[string]any{"tahunHijri": r.TahunHijri, "bulanHijri": r.BulanHijri}
		putGlobalNums(m, r.P1, r.U1, r.U2, r.Mx, r.U3, r.U4, r.P4, r.DurasiPenumbral, r.DurasiUmbral,
			r.DurasiTotal, r.MagnitudePenumbral, r.MagnitudeUmbral, r.RadiusPenumbral, r.RadiusUmbral)
		putLocalNums(m,
			[]*float64{r.AzmP1, r.AzmU1, r.AzmU2, r.AzmMx, r.AzmU3, r.AzmU4, r.AzmP4},
			[]*float64{r.AltP1, r.AltU1, r.AltU2, r.AltMx, r.AltU3, r.AltU4, r.AltP4},
			r.DeltaT)
		var jde any
		if r.Besselian != nil {
			jde = r.Besselian.Jde
		}
		m["besselianJde"] = jde
		m["sunData"] = serBody(r.SunData)
		m["moonData"] = serBody(r.MoonData)
		m["jenis"] = r.Jenis
		return m
	}

	i := func(o map[string]any, k string) int { return int(toFloat(o[k])) }
	d := func(o map[string]any, k string) float64 { return toFloat(o[k]) }

	timeScale := func(v any) TimeScale {
		for _, ts := range []TimeScale{TimeScaleJdTD, TimeScaleJdUT} {
			if string(ts) == v {
				return ts
			}
		}
		panic(fmt.Sprintf("timeScale tidak dikenal: %v", v))
	}

	var svc LunarEclipseService
	runParity(t, "lunar", func(fn string, a args) (any, error) {
		switch fn {
		case "lBesselian":
			return serBessel(svc.LBesselian(a.I(0), a.I(1))), nil
		case "lunarEclipseGlobal":
			o := a.Map(0)
			return serGlobal(svc.LunarEclipseGlobal(i(o, "blnH"), i(o, "thnH"))), nil
		case "lunarEclipseLocal":
			o := a.Map(0)
			return serLocal(svc.LunarEclipseLocal(i(o, "blnH"), i(o, "thnH"), d(o, "gLon"), d(o, "gLat"),
				d(o, "elev"), d(o, "pres"), d(o, "temp"), d(o, "tmZn"))), nil
		case "lunarEclipseGlobalRangeHijri":
			o := a.Map(0)
			out := []any{}
			for _, r := range svc.LunarEclipseGlobalRangeHijri(i(o, "tahunAwalH"), i(o, "tahunAkhirH")) {
				out = append(out, serGlobalSummary(r))
			}
			return out, nil
		case "lunarEclipseLocalRangeHijri":
			o := a.Map(0)
			out := []any{}
			for _, r := range svc.LunarEclipseLocalRangeHijri(i(o, "tahunAwalH"), i(o, "tahunAkhirH"),
				d(o, "gLon"), d(o, "gLat"), d(o, "elev"), d(o, "pres"), d(o, "temp"), d(o, "tmZn"),
				timeScale(o["timeScale"])) {
				out = append(out, serLocalSummary(r))
			}
			return out, nil
		}
		return nil, errUnknownFn(fn)
	})
}
