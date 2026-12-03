package persistimes

import (
	"fmt"
	"math"
	"testing"
)

// Daftar field model, sama dengan serialisasi eksplisit di generator/bin/gen_solar.dart
// (repo persis-times-fixtures).
var (
	solarParityGlobalKeys = []string{
		"ada", "keterangan", "besselian", "p1TD", "u1TD", "c1TD", "u2TD", "p2TD", "mxTD", "p3TD", "u3TD", "c2TD",
		"u4TD", "p4TD", "p1UT", "u1UT", "c1UT", "u2UT", "p2UT", "mxUT", "p3UT", "u3UT", "c2UT", "u4UT", "p4UT",
		"lonP1", "lonU1", "lonC1", "lonU2", "lonP2", "lonMx", "lonP3", "lonU3", "lonC2", "lonU4", "lonP4", "latP1",
		"latU1", "latC1", "latU2", "latP2", "latMx", "latP3", "latU3", "latC2", "latU4", "latP4", "azmP1", "azmU1",
		"azmC1", "azmU2", "azmP2", "azmMx", "azmP3", "azmU3", "azmC2", "azmU4", "azmP4", "altP1", "altU1", "altC1",
		"altU2", "altP2", "altMx", "altP3", "altU3", "altC2", "altU4", "altP4", "magnitude", "jenis",
		"durasiTotalitas", "lebar", "sunEphemeris", "moonEphemeris"}
	solarParityGlobalSumKeys = []string{
		"tahunHijri", "bulanHijri", "p1TD", "u1TD", "c1TD", "u2TD", "p2TD", "mxTD", "p3TD", "u3TD", "c2TD", "u4TD",
		"p4TD", "p1UT", "u1UT", "c1UT", "u2UT", "p2UT", "mxUT", "p3UT", "u3UT", "c2UT", "u4UT", "p4UT", "lonP1",
		"lonU1", "lonC1", "lonU2", "lonP2", "lonMx", "lonP3", "lonU3", "lonC2", "lonU4", "lonP4", "latP1", "latU1",
		"latC1", "latU2", "latP2", "latMx", "latP3", "latU3", "latC2", "latU4", "latP4", "azmP1", "azmU1", "azmC1",
		"azmU2", "azmP2", "azmMx", "azmP3", "azmU3", "azmC2", "azmU4", "azmP4", "altP1", "altU1", "altC1", "altU2",
		"altP2", "altMx", "altP3", "altU3", "altC2", "altU4", "altP4", "magnitude", "durasiTotalitas", "lebar",
		"jenis", "besselian", "sunEphemeris", "moonEphemeris"}
	solarParityLocalKeys = []string{
		"ada", "keterangan", "besselian", "u1TD", "u2TD", "mxTD", "u3TD", "u4TD", "u1UT", "u2UT", "mxUT", "u3UT",
		"u4UT", "altU1", "altU2", "altMx", "altU3", "altU4", "azmU1", "azmU2", "azmMx", "azmU3", "azmU4",
		"sunEphemeris", "moonEphemeris", "magnitude", "obscuration", "jenis", "durasiGerhana", "durasiTotalitas"}
	solarParityLocalSumKeys = []string{
		"tahunHijri", "bulanHijri", "u1TD", "u2TD", "mxTD", "u3TD", "u4TD", "u1UT", "u2UT", "mxUT", "u3UT", "u4UT",
		"altU1", "altU2", "altMx", "altU3", "altU4", "azmU1", "azmU2", "azmMx", "azmU3", "azmU4", "magnitude",
		"obscuration", "durasiTotalitas", "durasiGerhana", "sunEphemeris", "moonEphemeris", "besselian", "jenis"}
	solarParityEphKeys = []string{"ra", "dec", "sd", "hp"}
)

// solarParityBesselJSON: serialisasi Besselian sama dengan gen_solar.dart (termasuk getter isValid).
func solarParityBesselJSON(b *SolarBesselianResult) any {
	if b == nil {
		return nil
	}
	var arr = func(v []float64) any {
		if v == nil {
			return nil
		}
		return v
	}
	return map[string]any{
		"jde":     b.Jde,
		"deltaT":  b.DeltaT,
		"t0":      b.T0,
		"x":       arr(b.X),
		"y":       arr(b.Y),
		"d":       arr(b.D),
		"mu":      arr(b.Mu),
		"l1":      arr(b.L1),
		"l2":      arr(b.L2),
		"tanf1":   b.Tanf1,
		"tanf2":   b.Tanf2,
		"isValid": b.IsValid(),
	}
}

// solarParityToJSON: model hasil → map berisi kunci keys saja, sama dengan toJson di solar.test.ts. Field dibaca
// lewat tag json (struct dinormalisasi oleh norm); kunci yang tidak ada di struct dianggap bug port.
func solarParityToJSON(r any, keys []string) any {
	if r == nil {
		return nil
	}
	besselian := func() any { return nil }
	switch v := r.(type) {
	case *SolarEclipseGlobalResult:
		if v == nil {
			return nil
		}
		besselian = func() any { return solarParityBesselJSON(v.Besselian) }
	case *SolarEclipseLocalResult:
		if v == nil {
			return nil
		}
		besselian = func() any { return solarParityBesselJSON(v.Besselian) }
	case SolarEclipseGlobalSummary:
		besselian = func() any { return solarParityBesselJSON(v.Besselian) }
	case SolarEclipseLocalSummary:
		besselian = func() any { return solarParityBesselJSON(v.Besselian) }
	case *EclipseEphemerisBody:
		if v == nil {
			return nil
		}
	case *EclipseEphemerisBodyGlobal:
		if v == nil {
			return nil
		}
	}
	m, ok := norm(r).(map[string]any)
	if !ok {
		panic(fmt.Sprintf("bukan objek: %T", r))
	}
	o := map[string]any{}
	for _, k := range keys {
		v, present := m[k]
		if !present {
			panic(fmt.Sprintf("kunci %q tidak ada di %T", k, r))
		}
		switch k {
		case "besselian":
			o[k] = besselian()
		case "sunEphemeris", "moonEphemeris":
			if v == nil {
				o[k] = nil
			} else {
				o[k] = solarParityPick(v.(map[string]any), solarParityEphKeys)
			}
		default:
			o[k] = v
		}
	}
	return o
}

func solarParityPick(m map[string]any, keys []string) map[string]any {
	o := map[string]any{}
	for _, k := range keys {
		v, present := m[k]
		if !present {
			panic(fmt.Sprintf("kunci %q tidak ada", k))
		}
		o[k] = v
	}
	return o
}

func solarParityMapAll[T any](rs []T, keys []string) []any {
	out := []any{}
	for _, r := range rs {
		out = append(out, solarParityToJSON(r, keys))
	}
	return out
}

func solarParityTS(n string) TimeScale {
	for _, t := range []TimeScale{TimeScaleJdTD, TimeScaleJdUT} {
		if string(t) == n {
			return t
		}
	}
	panic("TimeScale tidak dikenal: " + n)
}

// Paritas SolarEclipseService (gerhana Matahari) dengan Dart (fixture solar). Terjemahan test/solar.test.ts,
// termasuk serialisasi eksplisitnya.
func TestSolarParity(t *testing.T) {
	s := &SolarEclipseService{}
	runParityWith(t, "solar", func(fn string, a args) (any, error) {
		switch fn {
		case "sBesselian":
			return solarParityBesselJSON(s.SBesselian(a.I(0), a.I(1))), nil
		case "solarEclipseGlobal":
			return solarParityToJSON(s.SolarEclipseGlobal(a.I(0), a.I(1)), solarParityGlobalKeys), nil
		case "solarEclipseLocal":
			return solarParityToJSON(
				s.SolarEclipseLocal(a.I(0), a.I(1), a.D(2), a.D(3), a.D(4), a.D(5), a.D(6), a.D(7)),
				solarParityLocalKeys), nil
		case "solarEclipseGlobalRangeHijri":
			return solarParityMapAll(s.SolarEclipseGlobalRangeHijri(a.I(0), a.I(1), solarParityTS(a.S(2))),
				solarParityGlobalSumKeys), nil
		case "solarEclipseLocalRangeHijri":
			return solarParityMapAll(s.SolarEclipseLocalRangeHijri(a.I(0), a.I(1), a.D(2), a.D(3), a.D(4), a.D(5),
				a.D(6), a.D(7), solarParityTS(a.S(8))), solarParityLocalSumKeys), nil
		}
		return nil, errUnknownFn(fn)
	}, parityOpts{
		tol: relTol,
		// Gerhana non-sentral (mis. cincin non-sentral 29 April 2014): sumbu bayangan tidak mengenai Bumi,
		// sehingga `lebar` jalur tidak terdefinisi dan Dart menghasilkan angka ~1e17–1e18 dari pembagian
		// mendekati nol. Nilainya berbeda antara libm macOS dan Linux, jadi dibandingkan sebagai penanda saja.
		canonical: markDegenerate("lebar", func(v float64) bool { return math.Abs(v) > 1e5 }),
	})
}
