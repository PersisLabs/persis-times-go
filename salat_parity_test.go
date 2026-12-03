package persistimes

import (
	"fmt"
	"testing"
)

// Paritas PrayerMethod, WaktuSalat, SalatService, CalendarService, SunService, MoonService dengan Dart (fixture
// salat). Terjemahan SalatParityTest.java (= test/salat.test.ts), termasuk serialisasi eksplisitnya (sama dengan
// generator/bin/gen_salat.dart di repo persis-times-fixtures).

func salatPmJSON(p *PrayerMethod) map[string]any {
	if p == nil {
		return map[string]any{"null": true}
	}
	return map[string]any{
		"name":                          p.Name,
		"hmSubuh":                       p.HmSubuh,
		"hmIsya":                        p.HmIsya,
		"isCustom":                      p.IsCustom,
		"isyaMenitSetelahMagrib":        p.IsyaMenitSetelahMagrib,
		"isyaMenitSetelahMagribRamadan": p.IsyaMenitSetelahMagribRamadan,
		"isyaBerbasisInterval":          p.IsyaBerbasisInterval(),
	}
}

func salatSvJSON(v SalatValue) map[string]any {
	return map[string]any{
		"time":     v.Time,
		"status":   v.Status.Value(),
		"label":    v.Status.Label(),
		"isNormal": v.IsNormal(),
	}
}

func salatDailyJSON(r SalatDailyResult) map[string]any {
	return map[string]any{
		"subuh":     salatSvJSON(r.Subuh),
		"syuruk":    salatSvJSON(r.Syuruk),
		"duha":      salatSvJSON(r.Duha),
		"zuhur":     salatSvJSON(r.Zuhur),
		"asar":      salatSvJSON(r.Asar),
		"magrib":    salatSvJSON(r.Magrib),
		"isya":      salatSvJSON(r.Isya),
		"nisfuLail": salatSvJSON(r.NisfuLail),
	}
}

// salatPm: argumen metode di fixture: nama predefined atau {custom: [nama, hmSubuh, hmIsya]}.
func salatPm(spec any) PrayerMethod {
	if s, ok := spec.(string); ok {
		p := PrayerMethodFromName(s)
		if p == nil {
			panic(fmt.Sprintf("metode tidak dikenal: %s", s))
		}
		return *p
	}
	c := spec.(map[string]any)["custom"].([]any)
	return PrayerMethodCustom(c[0].(string), toFloat(c[1]), toFloat(c[2]))
}

func salatI(o map[string]any, k string) int     { return int(toFloat(o[k])) }
func salatD(o map[string]any, k string) float64 { return toFloat(o[k]) }

func salatIn(o map[string]any, k string) *int {
	if o[k] == nil {
		return nil
	}
	return Ptr(salatI(o, k))
}

func salatDn(o map[string]any, k string) *float64 {
	if o[k] == nil {
		return nil
	}
	return Ptr(salatD(o, k))
}

func TestSalatParity(t *testing.T) {
	var ws WaktuSalat
	var svc SalatService
	var cal CalendarService
	var sun SunService
	var moon MoonService

	runParity(t, "salat", func(fn string, a args) (any, error) {
		switch fn {
		case "pm.predefined":
			out := make([]any, 0, len(PrayerMethodPredefined))
			for _, p := range PrayerMethodPredefined {
				out = append(out, salatPmJSON(&p))
			}
			return out, nil
		case "pm.fromName":
			return salatPmJSON(PrayerMethodFromName(a.S(0))), nil
		case "pm.custom":
			p := PrayerMethodCustom(a.S(0), a.D(1), a.D(2))
			return salatPmJSON(&p), nil
		case "ws.nisfuLail":
			return salatSvJSON(ws.NisfuLail(a.I(0), a.I(1), a.I(2), a.D(3), a.D(4), a.D(5), a.D(6), salatPm(a.Raw(7)))), nil
		case "ws.ihtiyathShalat":
			return ws.IhtiyathShalat(a.D(0), a.I(1)), nil
		case "svc.waktuSalatHarian":
			o := a.Map(0)
			var r *bool
			if b, ok := o["isRamadan"].(bool); ok {
				r = &b
			}
			return salatDailyJSON(svc.WaktuSalatHarian(salatI(o, "tglM"), salatI(o, "blnM"), salatI(o, "thnM"),
				salatD(o, "gLon"), salatD(o, "gLat"), salatD(o, "elev"), salatD(o, "tmZn"), salatPm(o["prayerMethod"]),
				salatIn(o, "ihtySubuh"), salatIn(o, "ihtySyuruk"), salatIn(o, "ihtyDuha"), salatIn(o, "ihtyZuhur"),
				salatIn(o, "ihtyAsar"), salatIn(o, "ihtyMagrib"), salatIn(o, "ihtyIsya"), salatIn(o, "ihtyNisfu"), r)), nil
		case "svc.getSalatRange":
			o := a.Map(0)
			return svc.GetSalatRange(salatI(o, "tglAwal"), salatI(o, "blnAwal"), salatI(o, "thnAwal"),
				salatI(o, "tglAkhir"), salatI(o, "blnAkhir"), salatI(o, "thnAkhir"), salatD(o, "gLon"),
				salatD(o, "gLat"), salatD(o, "elev"), salatD(o, "tmZn"), salatPm(o["prayerMethod"]),
				salatIn(o, "ihtySubuh"), salatIn(o, "ihtySyuruk"), salatIn(o, "ihtyDuha"), salatIn(o, "ihtyZuhur"),
				salatIn(o, "ihtyAsar"), salatIn(o, "ihtyMagrib"), salatIn(o, "ihtyIsya"), salatIn(o, "ihtyNisfu")), nil
		case "cal.namaBulanHijriah":
			return cal.NamaBulanHijriah(), nil
		case "sun.calculate":
			o := a.Map(0)
			return sun.Calculate(salatI(o, "tglM"), salatI(o, "blnM"), salatI(o, "thnM"), salatI(o, "jam"),
				salatI(o, "menit"), salatI(o, "detik"), salatD(o, "gLon"), salatD(o, "gLat"), salatD(o, "elev"),
				salatD(o, "tmZn"), salatD(o, "temp"), salatD(o, "pres"), salatDn(o, "deltaTOverride")), nil
		case "moon.calculate":
			o := a.Map(0)
			return moon.Calculate(salatI(o, "tglM"), salatI(o, "blnM"), salatI(o, "thnM"), salatI(o, "jam"),
				salatI(o, "menit"), salatI(o, "detik"), salatD(o, "gLon"), salatD(o, "gLat"), salatD(o, "elev"),
				salatD(o, "tmZn"), salatD(o, "temp"), salatD(o, "pres"), salatDn(o, "deltaTOverride")), nil

		// ── WaktuSalat (dispatch generik TS → svJson) ──
		case "ws.zuhur":
			return salatSvJSON(ws.Zuhur(a.I(0), a.I(1), a.I(2), a.D(3), a.D(4))), nil
		case "ws.asar":
			return salatSvJSON(ws.Asar(a.I(0), a.I(1), a.I(2), a.D(3), a.D(4), a.D(5))), nil
		case "ws.magrib":
			return salatSvJSON(ws.Magrib(a.I(0), a.I(1), a.I(2), a.D(3), a.D(4), a.D(5), a.D(6))), nil
		case "ws.isya":
			return salatSvJSON(ws.Isya(a.I(0), a.I(1), a.I(2), a.D(3), a.D(4), a.D(5), a.Dn(6))), nil
		case "ws.subuh":
			return salatSvJSON(ws.Subuh(a.I(0), a.I(1), a.I(2), a.D(3), a.D(4), a.D(5), a.Dn(6))), nil
		case "ws.syuruk":
			return salatSvJSON(ws.Syuruk(a.I(0), a.I(1), a.I(2), a.D(3), a.D(4), a.D(5), a.D(6))), nil
		case "ws.duha":
			return salatSvJSON(ws.Duha(a.I(0), a.I(1), a.I(2), a.D(3), a.D(4), a.D(5), a.D(6))), nil

		// ── CalendarService (dispatch generik TS) ──
		case "cal.abqMabims":
			return cal.AbqMabims(a.I(0), a.I(1)), nil
		case "cal.abqWujudulHilal":
			return cal.AbqWujudulHilal(a.I(0), a.I(1)), nil
		case "cal.abqUmmulQura":
			return cal.AbqUmmulQura(a.I(0), a.I(1)), nil
		case "cal.abqTurki":
			return cal.AbqTurki(a.I(0), a.I(1)), nil
		case "cal.serviceKalenderHijriahMABIMS":
			return cal.ServiceKalenderHijriahMABIMS(a.I(0), a.I(1), a.I(2)), nil
		case "cal.serviceKalenderHijriahWH":
			return cal.ServiceKalenderHijriahWH(a.I(0), a.I(1), a.I(2)), nil
		case "cal.serviceKalenderHijriahUQ":
			return cal.ServiceKalenderHijriahUQ(a.I(0), a.I(1), a.I(2)), nil
		case "cal.serviceKalenderHijriahTURKI":
			return cal.ServiceKalenderHijriahTURKI(a.I(0), a.I(1), a.I(2)), nil
		}
		return nil, errUnknownFn(fn)
	})
}
