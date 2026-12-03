package persistimes

import "testing"

// Paritas ArahKiblat, QiblaService, HisabAwalBulanService, PetaVisibilitasService dengan Dart (fixture hisab).
// ArahKiblat memakai parameter posisi; service memakai satu objek opsi (parameter bernama Dart) di args[0] yang di Go
// dipetakan ke parameter posisional. Dispatch generik TS ditulis eksplisit per "alias.method".
func TestHisabParity(t *testing.T) {
	var ak ArahKiblat
	var qs QiblaService
	var hs HisabAwalBulanService
	var pv PetaVisibilitasService

	d := func(o map[string]any, k string) float64 { return toFloat(o[k]) }
	dn := func(o map[string]any, k string) *float64 {
		if o[k] == nil {
			return nil
		}
		return Ptr(toFloat(o[k]))
	}
	i := func(o map[string]any, k string) int { return int(toFloat(o[k])) }
	// azQiblat: overload Java tanpa azQiblat = "spherical".
	az := func(o map[string]any) string {
		if v, ok := o["azQiblat"]; ok {
			s, _ := v.(string)
			return s
		}
		return "spherical"
	}

	runParity(t, "hisab", func(fn string, a args) (any, error) {
		switch fn {
		// ── ArahKiblat ──
		case "ak.arahQiblatSpherical":
			return ak.ArahQiblatSpherical(a.D(0), a.D(1)), nil
		case "ak.arahQiblaWithEllipsoidCorrection":
			return ak.ArahQiblaWithEllipsoidCorrection(a.D(0), a.D(1)), nil
		case "ak.arahQiblaVincenty":
			return ak.ArahQiblaVincenty(a.D(0), a.D(1), a.S(2)), nil
		case "ak.jarakQiblatSpherical":
			return ak.JarakQiblatSpherical(a.D(0), a.D(1)), nil
		case "ak.jarakQiblatEllipsoid":
			return ak.JarakQiblatEllipsoid(a.D(0), a.D(1)), nil
		case "ak.bayanganQiblatHarian":
			return ak.BayanganQiblatHarian(a.D(0), a.D(1), a.I(2), a.I(3), a.I(4), a.D(5), a.S(6), a.I(7)), nil
		case "ak.rashdulQiblat":
			return ak.RashdulQiblat(a.I(0), a.D(1), a.I(2)), nil
		case "ak.antipodaKabah":
			return ak.AntipodaKabah(a.I(0), a.D(1), a.I(2)), nil
		case "ak.rashdulQiblatBulan":
			return ak.RashdulQiblatBulan(a.I(0), a.D(1)), nil
		}
		o := a.Map(0)
		switch fn {
		// ── QiblaService ──
		case "qs.getQibla":
			return qs.GetQibla(i(o, "tglM"), i(o, "blnM"), i(o, "thnM"), d(o, "gLon"), d(o, "gLat"), d(o, "tmZn"),
				az(o)), nil
		case "qs.getQiblaRange":
			return qs.GetQiblaRange(i(o, "tglAwal"), i(o, "blnAwal"), i(o, "thnAwal"), i(o, "tglAkhir"),
				i(o, "blnAkhir"), i(o, "thnAkhir"), d(o, "gLon"), d(o, "gLat"), d(o, "tmZn"), az(o)), nil
		case "qs.getRashdulRange":
			return qs.GetRashdulRange(i(o, "tahunAwal"), i(o, "tahunAkhir"), d(o, "tmZn")), nil
		case "qs.getAntipodaRange":
			return qs.GetAntipodaRange(i(o, "tahunAwal"), i(o, "tahunAkhir"), d(o, "tmZn")), nil
		case "qs.getRashdulBulanRange":
			return qs.GetRashdulBulanRange(i(o, "tahunAwal"), i(o, "tahunAkhir"), d(o, "tmZn")), nil

		// ── HisabAwalBulanService ──
		case "hs.hitung":
			return hs.Hitung(i(o, "blnH"), i(o, "thnH"), d(o, "gLon"), d(o, "gLat"), d(o, "tmZn"),
				d(o, "elev"), d(o, "pres"), d(o, "temp"), i(o, "tbhHari"), i(o, "optKriteria")), nil

		// ── PetaVisibilitasService ──
		case "pv.preHitung":
			return pv.PreHitung(i(o, "blnH"), i(o, "thnH")), nil
		case "pv.hitung":
			return pv.Hitung(i(o, "blnH"), i(o, "thnH"), d(o, "gLon"), d(o, "gLat"), d(o, "tmZn"),
				i(o, "tbhHari"), dn(o, "jdIjtimak"), dn(o, "deltaT")), nil
		}
		return nil, errUnknownFn(fn)
	})
}
