package persistimes

import (
	"errors"
	"math"
	"testing"
)

// Paritas extras (rumus level aplikasi PERSIS TIMES) dengan Dart (fixture extras). Terjemahan dispatch
// ExtrasParityTest.java (dari test/extras.test.ts), termasuk serialisasi eksplisitnya.
func TestExtrasParity(t *testing.T) {
	ve := VisibilityEngine
	meeus := ve.AstroUntukAkurasi("Akurasi Sedang")
	vsop := ve.AstroUntukAkurasi("Akurasi Tinggi")
	ramadan := map[string]*RamadanHelper{}

	sn := func(a string) SunLike {
		if a == "meeus" {
			return meeus.Sn
		}
		return vsop.Sn
	}
	mo := func(a string) MoonLike {
		if a == "meeus" {
			return meeus.Mo
		}
		return vsop.Mo
	}
	// num: fixture null / angka / "NaN" / "Infinity" → *float64.
	num := func(v any) *float64 {
		if v == nil {
			return nil
		}
		return Ptr(toFloat(v))
	}
	d := func(o map[string]any, k string, def float64) float64 {
		if o[k] == nil {
			return def
		}
		return toFloat(o[k])
	}
	dn := func(o map[string]any, k string) *float64 { return num(o[k]) }
	i := func(o map[string]any, k string) int { return int(toFloat(o[k])) }
	sp := func(o map[string]any, k string) *string {
		if s, ok := o[k].(string); ok {
			return &s
		}
		return nil
	}
	// optics: new KastnerOptics(o) TS: field yang tidak ada memakai default.
	optics := func(o map[string]any) KastnerOptics {
		def := NewKastnerOptics()
		return KastnerOptics{N: d(o, "n", def.N), T: d(o, "t", def.T), DsD: d(o, "dsD", def.DsD),
			Usia: d(o, "usia", def.Usia), D: d(o, "d", def.D), M: d(o, "m", def.M),
			ThetaS: d(o, "thetaS", def.ThetaS)}
	}

	runParity(t, "extras", func(fn string, a args) (any, error) {
		switch fn {
		// ── visibility engine ──
		case "ve.qOdeh":
			return ve.QOdeh(a.D(0), a.D(1)), nil
		case "ve.qYallop":
			return ve.QYallop(a.D(0), a.D(1)), nil
		case "ve.bruin":
			return ve.Bruin(a.D(0), a.D(1)), nil
		case "ve.maunder":
			return ve.Maunder(a.D(0), a.D(1)), nil
		case "ve.saao":
			return ve.Saao(a.D(0), a.D(1)), nil
		case "ve.bisectLinear":
			k, c, thr, lim := a.D(0), a.D(1), a.D(2), a.D(3)
			return ve.Bisect(func(lon float64) float64 {
				if lon > lim {
					return math.Inf(-1)
				}
				return float64(lon*k) + c
			}, thr, 12), nil
		case "ve.calcSunset":
			return ve.CalcSunset(a.I(0), a.I(1), a.I(2), a.D(3), a.D(4), sn(a.S(5))), nil
		case "ve.sunsetValues":
			return ve.SunsetValues(a.I(0), a.I(1), a.I(2), a.D(3), a.D(4), a.D(5), sn(a.S(6)), mo(a.S(6))), nil
		case "ve.ghurub00UTCode":
			return ve.Ghurub00UTCode(a.I(0), a.I(1), a.I(2), a.D(3), a.D(4), sn(a.S(5))), nil
		case "ve.bisectMoonAlt0":
			return ve.BisectMoonAlt0(a.I(0), a.I(1), a.I(2), a.D(3), sn(a.S(4)), mo(a.S(4))), nil
		case "ve.bisectIjtimakTopo":
			return ve.BisectIjtimakTopo(a.I(0), a.I(1), a.I(2), a.D(3), a.I(4), a.I(5), sn(a.S(6)), mo(a.S(6))), nil
		case "ve.bisectAltLine":
			return ve.BisectAltLine(a.I(0), a.I(1), a.I(2), a.D(3), a.D(4), sn(a.S(5)), mo(a.S(5))), nil
		case "ve.bisectSunset00UT":
			return ve.BisectSunset00UT(a.I(0), a.I(1), a.I(2), a.D(3), sn(a.S(4))), nil
		case "ve.calcFajarNZUTC":
			return ve.CalcFajarNZUTC(a.D(0), a.D(1), sn(a.S(2))), nil
		case "ve.computeVisibility":
			p := a.Map(0)
			return ve.ComputeVisibility(VisibilityComputeParams{BlnH: i(p, "blnH"), ThnH: i(p, "thnH"),
				TbhHari: i(p, "tbhHari"), LatStep: dn(p, "latStep"), Method: sp(p, "method"),
				SubuhAngle: dn(p, "subuhAngle"), Akurasi: sp(p, "akurasi")}), nil

		// ── Kastner ──
		case "ks.hitung":
			p := a.Map(0)
			o := p["obs"].(map[string]any)
			obs := KastnerObserver{Name: o["name"].(string), Lat: d(o, "lat", 0), Lon: d(o, "lon", 0),
				Elev: d(o, "elev", 0), Tz: d(o, "tz", 7), Temp: d(o, "temp", 10), Pres: d(o, "pres", 1010)}
			mode, err := KastnerModeFromValue(p["mode"].(string))
			if err != nil {
				return nil, err
			}
			r, err := KastnerCalculator.Hitung(KastnerInput{BlnH: i(p, "blnH"), ThnH: i(p, "thnH"),
				TambahHari: i(p, "tambahHari"), JumlahMenit: i(p, "jumlahMenit"), Mode: mode, Obs: obs,
				Sky: optics(p["sky"].(map[string]any)), Hilal: optics(p["hilal"].(map[string]any))})
			if err != nil {
				var se *StateError
				if !errors.As(err, &se) {
					t.Errorf("ks.hitung: galat bukan *StateError: %v", err)
				}
				return nil, err
			}
			out := norm(r).(map[string]any)
			out["csv"] = r.ToCsv()
			return out, nil
		case "ks.optics":
			o := optics(a.Map(0))
			return map[string]any{"ft": o.Ft(), "de": o.De(), "dm": o.Dm(), "fp": o.Fp(), "fa": o.Fa(),
				"fm": o.Fm(), "fr": o.Fr()}, nil
		case "ks.gabungkanKata":
			return Kastner.GabungkanKata(a.S(0)), nil
		case "ks.lokasiUntukJudul":
			return Kastner.LokasiUntukJudul(a.S(0)), nil

		// ── Vincenty ──
		case "vc.vincentyLokasi1":
			return Vincenty.VincentyLokasi1(a.D(0), a.D(1), a.D(2), a.D(3), a.S(4)), nil
		case "vc.hitungKm":
			return Vincenty.HitungJarakKm(a.D(0), a.D(1), a.D(2), a.D(3)), nil
		case "vc.parseKoordinat":
			if r := Vincenty.ParseKoordinat(a.S(0)); r != nil {
				return r, nil
			}
			return nil, nil

		// ── Kurva visib ──
		case "kv.toMari":
			return KurvaVisib.ToMari(a.D(0)), nil
		case "kv.fromMari":
			return KurvaVisib.FromMari(a.D(0)), nil
		case "kv.odehQ":
			return KurvaVisib.OdehQ(a.D(0), a.D(1), a.D(2), a.D(3)), nil
		case "kv.dazAt":
			return KurvaVisib.DazPadaTinggi(a.D(0), a.D(1), a.D(2)), nil
		case "kv.odeh":
			return KurvaVisib.BatasZonaOdeh(a.D(0), a.D(1), a.D(2), a.D(3)), nil
		case "kv.compute":
			p := a.Map(0)
			var cities []KurvaCity
			for _, co := range p["cities"].([]any) {
				c := co.(map[string]any)
				cities = append(cities, KurvaCity{Key: c["key"].(string), Name: c["name"].(string),
					Prov: c["prov"].(string), Lat: d(c, "lat", 0), Lon: d(c, "lon", 0), Elev: dn(c, "elev"),
					Tz: dn(c, "tz")})
			}
			r := KurvaVisib.ComputeKurvaVisib(KurvaVisibParams{BlnH: i(p, "blnH"), ThnH: i(p, "thnH"),
				TbhHari: i(p, "tbhHari"), Cities: cities})
			zones := []any{}
			mabims := []any{}
			for _, pt := range r.Points {
				zones = append(zones, KurvaVisib.ZonaOdeh(pt))
				mabims = append(mabims, KurvaVisib.MemenuhiMabims364G(pt))
			}
			return map[string]any{"points": r.Points, "meta": r.Meta, "zones": zones, "mabims364G": mabims,
				"refs": KurvaVisib.RefsFor(r.Points)}, nil

		// ── Hari raya ──
		case "hr.hitungHariRaya":
			return HariRaya.HitungHariRaya(a.S(0), TanggalSipil{Tahun: a.I(1), Bulan: a.I(2), Tanggal: a.I(3)}), nil
		case "hr.cjdnAwalBulan":
			return HariRaya.CjdnAwalBulan(a.S(0), a.I(1), a.I(2)), nil
		case "hr.isRamadanMalam":
			key := a.S(3)
			h, ok := ramadan[key]
			if !ok {
				h = &RamadanHelper{}
				ramadan[key] = h
			}
			return h.IsRamadanMalam(a.I(0), a.I(1), a.I(2), key), nil

		// ── Fase Bulan ──
		case "mp.computeYearEvents":
			out := []any{}
			for _, e := range FaseBulan.FaseBulanSetahun(a.I(0), a.D(1)) {
				out = append(out, map[string]any{"tahun": e.Tahun, "bulan": e.Bulan, "tanggal": e.Tanggal,
					"hour": e.Hour, "kind": e.Kind})
			}
			return out, nil

		// ── Lingkaran kontak gerhana Bulan ──
		case "le.buildContactCircles":
			contacts := a.Map(0)
			out := []any{}
			for _, c := range GerhanaBulanPeta.BuildContactCircles(func(k string) *float64 { return num(contacts[k]) }) {
				pts := []TitikPeta{}
				for j := range c.Points {
					if j%45 == 0 {
						pts = append(pts, c.Points[j])
					}
				}
				segments := []int{}
				for _, s := range GerhanaBulanPeta.SplitAtAntimeridian(c.Points) {
					segments = append(segments, len(s))
				}
				out = append(out, map[string]any{"key": c.Key, "n": len(c.Points), "points": pts,
					"segments": segments})
			}
			return out, nil
		}
		return nil, errUnknownFn(fn)
	})
}
