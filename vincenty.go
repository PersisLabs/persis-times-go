package persistimes

import (
	"math"
	"regexp"
	"strings"
)

// Vincenty: port extras/vincenty.ts (rumus jarak dari jarak_safar_page.dart, aplikasi PERSIS TIMES,
// lib/pages/lainnya_page/): Vincenty inverse pada ellipsoid WGS84 (pola arahQiblaVincenty persis_times dengan titik
// acuan = lokasi 1), jarak km, dan parser koordinat teks (DMS / desimal).
type vincenty struct{}

// Vincenty: lihat vincenty.
var Vincenty vincenty

const vincentyNum = `([0-9]+(?:\.[0-9]+)?)`

var (
	vincentyPDms = regexp.MustCompile(vincentyNum + extrasJsWs + `*°` + extrasJsWs + `*(?:` + vincentyNum +
		extrasJsWs + `*['′]` + extrasJsWs + `*)?(?:` + vincentyNum + extrasJsWs + `*["″]` + extrasJsWs + `*)?(` +
		extrasCIWord("LU") + `|` + extrasCIWord("LS") + `|` + extrasCIWord("BT") + `|` + extrasCIWord("BB") + `|` +
		extrasCIWord("N") + `|` + extrasCIWord("S") + `|` + extrasCIWord("E") + `|` + extrasCIWord("W") + `)`)
	vincentyPAngka = regexp.MustCompile(`-?[0-9]+(?:\.[0-9]+)?`)
)

// VincentyLokasi1: port 1:1 _vincentyLokasi1(gLon, gLat, lat1, lon1, optResult). (gLat, gLon) = lokasi 2 (tujuan),
// (lat1, lon1) = lokasi 1 (asal).
//
// optResult: "Dist" (default Dart) = jarak meter; "QtoP" = azimut awal di lokasi 1 menuju lokasi 2; "PtoQ" = azimut
// di lokasi 2 menuju lokasi 1 (back azimuth); lainnya = jarak meter. Titik identik → 0.
func (vincenty) VincentyLokasi1(gLon, gLat, lat1, lon1 float64, optResult string) float64 {
	var mf MathFunction
	gLatLokasi1 := lat1
	gLonLokasi1 := lon1

	f := 1.0 / 298.257223563
	ae := 6378137.0
	be := 6356752.31424518

	u1 := math.Atan((1 - f) * math.Tan(mf.Rad(gLatLokasi1)))
	u2 := math.Atan((1 - f) * math.Tan(mf.Rad(gLat)))
	l0 := mf.Rad(gLon - gLonLokasi1)

	// Titik identik → jarak 0 (hindari NaN dari pembagian oleh sSigma = 0)
	if gLat == gLatLokasi1 && gLon == gLonLokasi1 {
		return 0.0
	}

	lambda := l0
	var lambda0, sigma, sAlpha, c2Alpha, c2SigmaM, cSigma, sSigma float64
	iterlimit := 0

	for {
		iterlimit++
		lambda0 = lambda
		cSigma = math.Sin(u1)*math.Sin(u2) + math.Cos(u1)*math.Cos(u2)*math.Cos(lambda)
		sSigma = math.Sqrt(
			math.Pow(math.Cos(u2)*math.Sin(lambda), 2.0) +
				math.Pow(math.Cos(u1)*math.Sin(u2)-math.Sin(u1)*math.Cos(u2)*math.Cos(lambda), 2.0))
		sigma = math.Atan2(sSigma, cSigma)
		sAlpha = (math.Cos(u1) * math.Cos(u2) * math.Sin(lambda)) / sSigma
		c2Alpha = 1.0 - math.Pow(sAlpha, 2.0)
		c2SigmaM = cSigma - (2.0*math.Sin(u1)*math.Sin(u2))/c2Alpha
		c := (f / 16.0) * c2Alpha * (4.0 + f*(4.0-3.0*c2Alpha))
		lambda = l0 +
			(1.0-c)*f*sAlpha*
				(sigma+c*sSigma*(c2SigmaM+c*cSigma*(-1.0+2.0*math.Pow(c2SigmaM, 2.0))))
		if !(math.Abs(lambda-lambda0) > 1e-12 && iterlimit < 100) {
			break
		}
	}

	alpha1 := math.Atan2(
		math.Cos(u2)*math.Sin(lambda),
		math.Cos(u1)*math.Sin(u2)-math.Sin(u1)*math.Cos(u2)*math.Cos(lambda))
	alpha2 := math.Atan2(
		math.Cos(u1)*math.Sin(lambda),
		-math.Sin(u1)*math.Cos(u2)+math.Cos(u1)*math.Sin(u2)*math.Cos(lambda))

	up2 := (c2Alpha * (math.Pow(ae, 2.0) - math.Pow(be, 2.0))) / math.Pow(be, 2.0)
	a := 1 + (up2/16384)*(4096+up2*(-768+up2*(320-175*up2)))
	b := (up2 / 1024) * (256 + up2*(-128+up2*(74-47*up2)))

	dSigma := b * sSigma *
		(c2SigmaM +
			0.25*b*
				(cSigma*(-1+2*math.Pow(c2SigmaM, 2.0))-
					(1.0/6)*b*c2SigmaM*(-3+4*math.Pow(sSigma, 2.0))*
						(-3+4*math.Pow(c2SigmaM, 2.0))))
	s := be * a * (sigma - dSigma)

	switch optResult {
	case "PtoQ":
		return mf.Mod(180+mf.Deg(alpha2), 360.0)
	case "QtoP":
		return mf.Mod(mf.Deg(alpha1), 360.0)
	default:
		return s
	}
}

// VincentyDistance: Vincenty inverse WGS84 dari titik 1 (lat1, lon1) ke titik 2 (lat2, lon2). Nilai identik dengan
// _vincentyLokasi1 aplikasi (opsi "Dist", "QtoP", "PtoQ").
func (v vincenty) VincentyDistance(lat1, lon1, lat2, lon2 float64) VincentyResult {
	jarakMeter := v.VincentyLokasi1(lon2, lat2, lat1, lon1, "Dist")
	return VincentyResult{
		JarakMeter:  jarakMeter,
		JarakKm:     jarakMeter / 1000.0,
		AzimutAwal:  v.VincentyLokasi1(lon2, lat2, lat1, lon1, "QtoP"),
		AzimutBalik: v.VincentyLokasi1(lon2, lat2, lat1, lon1, "PtoQ"),
	}
}

// HitungJarakKm: jarak lokasi 1 → lokasi 2 dalam km (_hitungKm); nil bila hasil NaN/∞ (mis. titik antipodal tak
// konvergen).
func (v vincenty) HitungJarakKm(lat1, lon1, lat2, lon2 float64) *float64 {
	meter := v.VincentyLokasi1(lon2, lat2, lat1, lon1, "Dist")
	if !isFinite(meter) {
		return nil
	}
	return Ptr(meter / 1000.0)
}

// ParseKoordinat: baca koordinat dari teks (_parseKoordinat): format DMS (6° 58′ 15.87″ LS | 107° 31′ 2.77″ BT,
// juga N/S/E/W) atau desimal (-6.971087, 107.517437). Hasil [lintang, bujur] atau nil. Rentang tidak divalidasi
// (aplikasi memeriksa |lat| ≤ 90, |lon| ≤ 180 terpisah).
func (vincenty) ParseKoordinat(teks string) []float64 {
	dms := vincentyPDms.FindAllStringSubmatchIndex(teks, -1)

	if len(dms) >= 2 {
		var lat, lon *float64
		grp := func(m []int, g int) (string, bool) {
			if m[2*g] < 0 {
				return "", false
			}
			return teks[m[2*g]:m[2*g+1]], true
		}
		for _, m := range dms {
			g1, _ := grp(m, 1)
			d := parseFloat(g1)
			mn := 0.0
			if g2, ok := grp(m, 2); ok {
				mn = parseFloat(g2)
			}
			sc := 0.0
			if g3, ok := grp(m, 3); ok {
				sc = parseFloat(g3)
			}
			g4, _ := grp(m, 4)
			h := strings.ToUpper(g4)
			v := d + mn/60 + sc/3600
			if h == "S" || h == "LS" || h == "W" || h == "BB" {
				v = -v
			}
			isLat := h == "N" || h == "S" || h == "LU" || h == "LS"
			if isLat && lat == nil {
				lat = Ptr(v)
			} else if !isLat && lon == nil {
				lon = Ptr(v)
			}
		}
		if lat != nil && lon != nil {
			return []float64{*lat, *lon}
		}
	}

	var angka []float64
	for _, s := range vincentyPAngka.FindAllString(teks, -1) {
		angka = append(angka, parseFloat(s))
	}
	if len(angka) < 2 {
		return nil
	}
	return []float64{angka[0], angka[1]}
}
