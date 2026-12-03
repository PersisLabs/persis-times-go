package persistimes

import "math"

// SolarEclipseService: port SolarEclipseService (persis_times/lib/src/service/solar_eclipse_service.dart).
// Hisab gerhana Matahari dengan elemen Besselian: global (kontak P/U/C, jalur sentral)
// dan lokal (kontak U1–U4 untuk satu lokasi). Waktu hasil berupa JD (TD dan UT).
//
// Kode sengaja dipertahankan 1:1 dengan Dart (urutan operasi floating-point) agar hasil identik.
// Nilai nol siap pakai. Sn dan Mo bercache, jadi satu nilai SolarEclipseService tidak aman dipakai bersamaan dari
// beberapa goroutine; pakai lewat pointer.
type SolarEclipseService struct {
	JulianDay     JulianDay
	DynamicalTime DynamicalTime

	Sn SunFunction
	Mf MathFunction
	Mo MoonFunction
	Md MoonDistance
}

// SBesselian: elemen Besselian gerhana Matahari untuk bulan Hijriah tertentu; nil bila tidak ada konjungsi gerhana.
func (se *SolarEclipseService) SBesselian(hijriMonth, hijriYear int) *SolarBesselianResult {
	jdeSolarEclipse1 := se.Mo.JdeEclipseModified(hijriMonth, hijriYear, 1)

	if jdeSolarEclipse1 <= 0 {
		return nil
	}

	jdeSolarEclipse2 :=
		se.Mf.Floor(jdeSolarEclipse1) +
			(dartRound((jdeSolarEclipse1-se.Mf.Floor(jdeSolarEclipse1))*24))/24.0

	t0 :=
		dartRound(((jdeSolarEclipse2 + 0.5) - math.Floor(jdeSolarEclipse2+0.5)) * 24)

	deltaT := se.DynamicalTime.DeltaT(jdeSolarEclipse2)

	// === SUN ===
	arSm2 := se.Sn.SunGeocentricRightAscension(jdeSolarEclipse2-2.0/24, 0)
	arSm1 := se.Sn.SunGeocentricRightAscension(jdeSolarEclipse2-1.0/24, 0)
	arS00 := se.Sn.SunGeocentricRightAscension(jdeSolarEclipse2, 0)
	arSp1 := se.Sn.SunGeocentricRightAscension(jdeSolarEclipse2+1.0/24, 0)
	arSp2 := se.Sn.SunGeocentricRightAscension(jdeSolarEclipse2+2.0/24, 0)

	dSm2 := se.Sn.SunGeocentricDeclination(jdeSolarEclipse2-2.0/24, 0)
	dSm1 := se.Sn.SunGeocentricDeclination(jdeSolarEclipse2-1.0/24, 0)
	dS00 := se.Sn.SunGeocentricDeclination(jdeSolarEclipse2, 0)
	dSp1 := se.Sn.SunGeocentricDeclination(jdeSolarEclipse2+1.0/24, 0)
	dSp2 := se.Sn.SunGeocentricDeclination(jdeSolarEclipse2+2.0/24, 0)

	rSm2 := se.Sn.SunGeocentricDistance(jdeSolarEclipse2-2.0/24, 0, "AU")
	rSm1 := se.Sn.SunGeocentricDistance(jdeSolarEclipse2-1.0/24, 0, "AU")
	rS00 := se.Sn.SunGeocentricDistance(jdeSolarEclipse2, 0, "AU")
	rSp1 := se.Sn.SunGeocentricDistance(jdeSolarEclipse2+1.0/24, 0, "AU")
	rSp2 := se.Sn.SunGeocentricDistance(jdeSolarEclipse2+2.0/24, 0, "AU")

	// === MOON ===
	arMm2 := se.Mo.MoonGeocentricRightAscension(jdeSolarEclipse2-2.0/24, 0)
	arMm1 := se.Mo.MoonGeocentricRightAscension(jdeSolarEclipse2-1.0/24, 0)
	arM00 := se.Mo.MoonGeocentricRightAscension(jdeSolarEclipse2, 0)
	arMp1 := se.Mo.MoonGeocentricRightAscension(jdeSolarEclipse2+1.0/24, 0)
	arMp2 := se.Mo.MoonGeocentricRightAscension(jdeSolarEclipse2+2.0/24, 0)

	dMm2 := se.Mo.MoonGeocentricDeclination(jdeSolarEclipse2-2.0/24, 0)
	dMm1 := se.Mo.MoonGeocentricDeclination(jdeSolarEclipse2-1.0/24, 0)
	dM00 := se.Mo.MoonGeocentricDeclination(jdeSolarEclipse2, 0)
	dMp1 := se.Mo.MoonGeocentricDeclination(jdeSolarEclipse2+1.0/24, 0)
	dMp2 := se.Mo.MoonGeocentricDeclination(jdeSolarEclipse2+2.0/24, 0)

	hpMm2 := se.Mo.MoonEquatorialHorizontalParallax(
		jdeSolarEclipse2-2.0/24,
		0)
	hpMm1 := se.Mo.MoonEquatorialHorizontalParallax(
		jdeSolarEclipse2-1.0/24,
		0)
	hpM00 := se.Mo.MoonEquatorialHorizontalParallax(jdeSolarEclipse2, 0)
	hpMp1 := se.Mo.MoonEquatorialHorizontalParallax(
		jdeSolarEclipse2+1.0/24,
		0)
	hpMp2 := se.Mo.MoonEquatorialHorizontalParallax(
		jdeSolarEclipse2+2.0/24,
		0)

	// === bm ===
	bm2 :=
		math.Sin(se.Mf.Rad(8.794/3600.0)) / rSm2 / math.Sin(se.Mf.Rad(hpMm2))
	bm1 :=
		math.Sin(se.Mf.Rad(8.794/3600.0)) / rSm1 / math.Sin(se.Mf.Rad(hpMm1))
	b00 :=
		math.Sin(se.Mf.Rad(8.794/3600.0)) / rS00 / math.Sin(se.Mf.Rad(hpM00))
	bp1 :=
		math.Sin(se.Mf.Rad(8.794/3600.0)) / rSp1 / math.Sin(se.Mf.Rad(hpMp1))
	bp2 :=
		math.Sin(se.Mf.Rad(8.794/3600.0)) / rSp2 / math.Sin(se.Mf.Rad(hpMp2))

	// === g1 ===
	g1m2 :=
		math.Cos(se.Mf.Rad(dSm2))*math.Cos(se.Mf.Rad(arSm2)) -
			bm2*math.Cos(se.Mf.Rad(dMm2))*math.Cos(se.Mf.Rad(arMm2))
	g1m1 :=
		math.Cos(se.Mf.Rad(dSm1))*math.Cos(se.Mf.Rad(arSm1)) -
			bm1*math.Cos(se.Mf.Rad(dMm1))*math.Cos(se.Mf.Rad(arMm1))
	g100 :=
		math.Cos(se.Mf.Rad(dS00))*math.Cos(se.Mf.Rad(arS00)) -
			b00*math.Cos(se.Mf.Rad(dM00))*math.Cos(se.Mf.Rad(arM00))
	g1p1 :=
		math.Cos(se.Mf.Rad(dSp1))*math.Cos(se.Mf.Rad(arSp1)) -
			bp1*math.Cos(se.Mf.Rad(dMp1))*math.Cos(se.Mf.Rad(arMp1))
	g1p2 :=
		math.Cos(se.Mf.Rad(dSp2))*math.Cos(se.Mf.Rad(arSp2)) -
			bp2*math.Cos(se.Mf.Rad(dMp2))*math.Cos(se.Mf.Rad(arMp2))

	// === g2 ===
	g2m2 :=
		math.Cos(se.Mf.Rad(dSm2))*math.Sin(se.Mf.Rad(arSm2)) -
			bm2*math.Cos(se.Mf.Rad(dMm2))*math.Sin(se.Mf.Rad(arMm2))
	g2m1 :=
		math.Cos(se.Mf.Rad(dSm1))*math.Sin(se.Mf.Rad(arSm1)) -
			bm1*math.Cos(se.Mf.Rad(dMm1))*math.Sin(se.Mf.Rad(arMm1))
	g200 :=
		math.Cos(se.Mf.Rad(dS00))*math.Sin(se.Mf.Rad(arS00)) -
			b00*math.Cos(se.Mf.Rad(dM00))*math.Sin(se.Mf.Rad(arM00))
	g2p1 :=
		math.Cos(se.Mf.Rad(dSp1))*math.Sin(se.Mf.Rad(arSp1)) -
			bp1*math.Cos(se.Mf.Rad(dMp1))*math.Sin(se.Mf.Rad(arMp1))
	g2p2 :=
		math.Cos(se.Mf.Rad(dSp2))*math.Sin(se.Mf.Rad(arSp2)) -
			bp2*math.Cos(se.Mf.Rad(dMp2))*math.Sin(se.Mf.Rad(arMp2))

	// === g3 ===
	g3m2 := math.Sin(se.Mf.Rad(dSm2)) - bm2*math.Sin(se.Mf.Rad(dMm2))
	g3m1 := math.Sin(se.Mf.Rad(dSm1)) - bm1*math.Sin(se.Mf.Rad(dMm1))
	g300 := math.Sin(se.Mf.Rad(dS00)) - b00*math.Sin(se.Mf.Rad(dM00))
	g3p1 := math.Sin(se.Mf.Rad(dSp1)) - bp1*math.Sin(se.Mf.Rad(dMp1))
	g3p2 := math.Sin(se.Mf.Rad(dSp2)) - bp2*math.Sin(se.Mf.Rad(dMp2))

	// === a ===
	am2 := se.Mf.Mod(se.Mf.Deg(math.Atan2(g2m2, g1m2)), 360.0)
	am1 := se.Mf.Mod(se.Mf.Deg(math.Atan2(g2m1, g1m1)), 360.0)
	a00 := se.Mf.Mod(se.Mf.Deg(math.Atan2(g200, g100)), 360.0)
	ap1 := se.Mf.Mod(se.Mf.Deg(math.Atan2(g2p1, g1p1)), 360.0)
	ap2 := se.Mf.Mod(se.Mf.Deg(math.Atan2(g2p2, g1p2)), 360.0)

	// === d === (lambda TS `dm` → method privat dm)

	dm2 := se.dm(g3m2, g1m2, g2m2)
	dm1 := se.dm(g3m1, g1m1, g2m1)
	d00 := se.dm(g300, g100, g200)
	dp1 := se.dm(g3p1, g1p1, g2p1)
	dp2 := se.dm(g3p2, g1p2, g2p2)

	// === gm === (lambda TS `gm` → method privat gm)

	gm2 := se.gm(g1m2, g2m2, g3m2)
	gm1 := se.gm(g1m1, g2m1, g3m1)
	g00 := se.gm(g100, g200, g300)
	gp1 := se.gm(g1p1, g2p1, g3p1)
	gp2 := se.gm(g1p2, g2p2, g3p2)

	// === xm === (lambda TS `xm` → method privat xm)

	xm2 := se.xm(dMm2, arMm2, am2, hpMm2)
	xm1 := se.xm(dMm1, arMm1, am1, hpMm1)
	x00 := se.xm(dM00, arM00, a00, hpM00)
	xp1 := se.xm(dMp1, arMp1, ap1, hpMp1)
	xp2 := se.xm(dMp2, arMp2, ap2, hpMp2)

	// === ym === (lambda TS `ym` → method privat ym)

	ym2 := se.ym(dMm2, dm2, arMm2, am2, hpMm2)
	ym1 := se.ym(dMm1, dm1, arMm1, am1, hpMm1)
	y00 := se.ym(dM00, d00, arM00, a00, hpM00)
	yp1 := se.ym(dMp1, dp1, arMp1, ap1, hpMp1)
	yp2 := se.ym(dMp2, dp2, arMp2, ap2, hpMp2)

	// === zm === (lambda TS `zm` → method privat zm)

	zm2 := se.zm(dMm2, dm2, arMm2, am2, hpMm2)
	zm1 := se.zm(dMm1, dm1, arMm1, am1, hpMm1)
	z00 := se.zm(dM00, d00, arM00, a00, hpM00)
	zp1 := se.zm(dMp1, dp1, arMp1, ap1, hpMp1)
	zp2 := se.zm(dMp2, dp2, arMp2, ap2, hpMp2)

	// === sin(f1,f2) ===
	sinf1m2 := 0.004664026 / (gm2 * rSm2)
	sinf1m1 := 0.004664026 / (gm1 * rSm1)
	sinf100 := 0.004664026 / (g00 * rS00)
	sinf1p1 := 0.004664026 / (gp1 * rSp1)
	sinf1p2 := 0.004664026 / (gp2 * rSp2)

	sinf2m2 := 0.004640784 / (gm2 * rSm2)
	sinf2m1 := 0.004640784 / (gm1 * rSm1)
	sinf200 := 0.004640784 / (g00 * rS00)
	sinf2p1 := 0.004640784 / (gp1 * rSp1)
	sinf2p2 := 0.004640784 / (gp2 * rSp2)

	// === tan(f1,f2) ===
	tanf1m2 := math.Tan(math.Asin(sinf1m2))
	tanf1m1 := math.Tan(math.Asin(sinf1m1))
	tanf100 := math.Tan(math.Asin(sinf100))
	tanf1p1 := math.Tan(math.Asin(sinf1p1))
	tanf1p2 := math.Tan(math.Asin(sinf1p2))

	tanf2m2 := math.Tan(math.Asin(sinf2m2))
	tanf2m1 := math.Tan(math.Asin(sinf2m1))
	tanf200 := math.Tan(math.Asin(sinf200))
	tanf2p1 := math.Tan(math.Asin(sinf2p1))
	tanf2p2 := math.Tan(math.Asin(sinf2p2))

	// === C1 & C2 ===
	c1m2 := zm2 + 0.2724880/sinf1m2
	c1m1 := zm1 + 0.2724880/sinf1m1
	c100 := z00 + 0.2724880/sinf100
	c1p1 := zp1 + 0.2724880/sinf1p1
	c1p2 := zp2 + 0.2724880/sinf1p2

	c2m2 := zm2 - 0.2722810/sinf2m2
	c2m1 := zm1 - 0.2722810/sinf2m1
	c200 := z00 - 0.2722810/sinf200
	c2p1 := zp1 - 0.2722810/sinf2p1
	c2p2 := zp2 - 0.2722810/sinf2p2

	// === l1 l2 ===
	l1m2 := c1m2 * tanf1m2
	l1m1 := c1m1 * tanf1m1
	l100 := c100 * tanf100
	l1p1 := c1p1 * tanf1p1
	l1p2 := c1p2 * tanf1p2

	l2m2 := c2m2 * tanf2m2
	l2m1 := c2m1 * tanf2m1
	l200 := c200 * tanf200
	l2p1 := c2p1 * tanf2p1
	l2p2 := c2p2 * tanf2p2

	// === GAST → mu ===
	gastm2 := se.Sn.GreenwichApparentSiderialTime(
		jdeSolarEclipse2-2.0/24,
		0)
	gastm1 := se.Sn.GreenwichApparentSiderialTime(
		jdeSolarEclipse2-1.0/24,
		0)
	gast00 := se.Sn.GreenwichApparentSiderialTime(jdeSolarEclipse2, 0)
	gastp1 := se.Sn.GreenwichApparentSiderialTime(
		jdeSolarEclipse2+1.0/24,
		0)
	gastp2 := se.Sn.GreenwichApparentSiderialTime(
		jdeSolarEclipse2+2.0/24,
		0)

	mum2 := se.Mf.Mod(gastm2-am2, 360.0)
	mum1 := se.Mf.Mod(gastm1-am1, 360.0)
	mu00 := se.Mf.Mod(gast00-a00, 360.0)
	mup1 := se.Mf.Mod(gastp1-ap1, 360.0)
	mup2 := se.Mf.Mod(gastp2-ap2, 360.0)

	// ---------------- Hasil Interpolasi ----------------

	return &SolarBesselianResult{
		Jde:    Ptr(jdeSolarEclipse2),
		DeltaT: Ptr(deltaT),
		T0:     Ptr(t0),

		X: []float64{
			se.Mf.Interp5(xm2, xm1, x00, xp1, xp2, 0),
			se.Mf.Interp5(xm2, xm1, x00, xp1, xp2, 1),
			se.Mf.Interp5(xm2, xm1, x00, xp1, xp2, 2),
			se.Mf.Interp5(xm2, xm1, x00, xp1, xp2, 3),
			se.Mf.Interp5(xm2, xm1, x00, xp1, xp2, 4),
		},

		Y: []float64{
			se.Mf.Interp5(ym2, ym1, y00, yp1, yp2, 0),
			se.Mf.Interp5(ym2, ym1, y00, yp1, yp2, 1),
			se.Mf.Interp5(ym2, ym1, y00, yp1, yp2, 2),
			se.Mf.Interp5(ym2, ym1, y00, yp1, yp2, 3),
			se.Mf.Interp5(ym2, ym1, y00, yp1, yp2, 4),
		},

		D: []float64{
			se.Mf.Interp5(dm2, dm1, d00, dp1, dp2, 0),
			se.Mf.Interp5(dm2, dm1, d00, dp1, dp2, 1),
			se.Mf.Interp5(dm2, dm1, d00, dp1, dp2, 2),
			se.Mf.Interp5(dm2, dm1, d00, dp1, dp2, 3),
			se.Mf.Interp5(dm2, dm1, d00, dp1, dp2, 4),
		},

		Mu: []float64{
			se.Mf.Interp5Angle(mum2, mum1, mu00, mup1, mup2, 0),
			se.Mf.Interp5Angle(mum2, mum1, mu00, mup1, mup2, 1),
			se.Mf.Interp5Angle(mum2, mum1, mu00, mup1, mup2, 2),
			se.Mf.Interp5Angle(mum2, mum1, mu00, mup1, mup2, 3),
			se.Mf.Interp5Angle(mum2, mum1, mu00, mup1, mup2, 4),
		},

		L1: []float64{
			se.Mf.Interp5(l1m2, l1m1, l100, l1p1, l1p2, 0),
			se.Mf.Interp5(l1m2, l1m1, l100, l1p1, l1p2, 1),
			se.Mf.Interp5(l1m2, l1m1, l100, l1p1, l1p2, 2),
			se.Mf.Interp5(l1m2, l1m1, l100, l1p1, l1p2, 3),
			se.Mf.Interp5(l1m2, l1m1, l100, l1p1, l1p2, 4),
		},

		L2: []float64{
			se.Mf.Interp5(l2m2, l2m1, l200, l2p1, l2p2, 0),
			se.Mf.Interp5(l2m2, l2m1, l200, l2p1, l2p2, 1),
			se.Mf.Interp5(l2m2, l2m1, l200, l2p1, l2p2, 2),
			se.Mf.Interp5(l2m2, l2m1, l200, l2p1, l2p2, 3),
			se.Mf.Interp5(l2m2, l2m1, l200, l2p1, l2p2, 4),
		},

		Tanf1: Ptr(tanf100),
		Tanf2: Ptr(tanf200),
	}
}

// Lambda lokal TS di sBesselian (dm, gm, xm, ym, zm) → method tak-ekspor (rumus & urutan operasi sama).

func (se *SolarEclipseService) dm(g3, g1, g2 float64) float64 {
	return se.Mf.Deg(math.Atan(g3 / math.Sqrt(g1*g1+g2*g2)))
}

func (se *SolarEclipseService) gm(g1, g2, g3 float64) float64 {
	return math.Sqrt(g1*g1 + g2*g2 + g3*g3)
}

func (se *SolarEclipseService) xm(dM, aM, a, hp float64) float64 {
	return (math.Cos(se.Mf.Rad(dM)) * math.Sin(se.Mf.Rad(aM-a))) /
		math.Sin(se.Mf.Rad(hp))
}

func (se *SolarEclipseService) ym(dM, d, aM, a, hp float64) float64 {
	return (math.Sin(se.Mf.Rad(dM))*math.Cos(se.Mf.Rad(d)) -
		math.Cos(se.Mf.Rad(dM))*
			math.Sin(se.Mf.Rad(d))*
			math.Cos(se.Mf.Rad(aM-a))) /
		math.Sin(se.Mf.Rad(hp))
}

func (se *SolarEclipseService) zm(dM, d, aM, a, hp float64) float64 {
	return (math.Sin(se.Mf.Rad(dM))*math.Sin(se.Mf.Rad(d)) +
		math.Cos(se.Mf.Rad(dM))*
			math.Cos(se.Mf.Rad(d))*
			math.Cos(se.Mf.Rad(aM-a))) /
		math.Sin(se.Mf.Rad(hp))
}

// SolarEclipseLocal: gerhana Matahari lokal (kontak U1–U4) untuk satu lokasi; nil bila tidak ada gerhana bulan itu.
// tmZn tidak dipakai di Dart.
func (se *SolarEclipseService) SolarEclipseLocal(blnH, thnH int, gLon, gLat, elev, pres, temp, tmZn float64) *SolarEclipseLocalResult {
	// CATATAN: parameter tmZn tidak dipakai di Dart.
	// 🔴 CEK DULU APAKAH ADA GERHANA
	bessel := se.SBesselian(blnH, thnH)

	if bessel == nil || !bessel.IsValid() {
		return nil
	}

	// ===================== Variabel =====================
	tMx := 0.0
	pi := 0.0
	S := 0.0
	C := 0.0
	xMx := 0.0
	yMx := 0.0
	dMx := 0.0
	muMx := 0.0
	l1Mx := 0.0
	l2Mx := 0.0
	xpMx := 0.0
	ypMx := 0.0
	hMx := 0.0
	pMx := 0.0
	qMx := 0.0
	rMx := 0.0
	prMx := 0.0
	qpMx := 0.0
	uMx := 0.0
	vMx := 0.0
	aMx := 0.0
	bMx := 0.0
	nMx := 0.0
	ppMx := 0.0
	aaMx := 0.0

	// ===================== Data Besselian =====================
	x := bessel.X
	y := bessel.Y
	d := bessel.D
	mu := bessel.Mu
	l1 := bessel.L1
	l2 := bessel.L2
	tanf1 := *bessel.Tanf1
	tanf2 := *bessel.Tanf2
	deltaT := *bessel.DeltaT
	t0 := *bessel.T0
	jde2 := *bessel.Jde

	tMx += ppMx
	// ===================== Iterasi 5 kali =====================
	for i := 1; i <= 5; i++ {
		pi = math.Atan(0.99664719 * math.Tan(se.Mf.Rad(gLat)))

		S = 0.99664719*math.Sin(pi) + (elev/6378140)*math.Sin(se.Mf.Rad(gLat))
		C = math.Cos(pi) + (elev/6378140)*math.Cos(se.Mf.Rad(gLat))

		xMx =
			x[0] +
				x[1]*tMx +
				x[2]*tMx*tMx +
				x[3]*tMx*tMx*tMx +
				x[4]*tMx*tMx*tMx*tMx
		yMx =
			y[0] +
				y[1]*tMx +
				y[2]*tMx*tMx +
				y[3]*tMx*tMx*tMx +
				y[4]*tMx*tMx*tMx*tMx
		dMx =
			d[0] +
				d[1]*tMx +
				d[2]*tMx*tMx +
				d[3]*tMx*tMx*tMx +
				d[4]*tMx*tMx*tMx*tMx

		muMx =
			mu[0] +
				mu[1]*tMx +
				mu[2]*tMx*tMx +
				mu[3]*tMx*tMx*tMx +
				mu[4]*tMx*tMx*tMx*tMx

		l1Mx =
			l1[0] +
				l1[1]*tMx +
				l1[2]*tMx*tMx +
				l1[3]*tMx*tMx*tMx +
				l1[4]*tMx*tMx*tMx*tMx
		l2Mx =
			l2[0] +
				l2[1]*tMx +
				l2[2]*tMx*tMx +
				l2[3]*tMx*tMx*tMx +
				l2[4]*tMx*tMx*tMx*tMx

		xpMx =
			x[1] +
				2*x[2]*tMx +
				3*x[3]*tMx*tMx +
				4*x[4]*tMx*tMx*tMx
		ypMx =
			y[1] +
				2*y[2]*tMx +
				3*y[3]*tMx*tMx +
				4*y[4]*tMx*tMx*tMx

		hMx = se.Mf.Rad(muMx + gLon - 0.00417807*deltaT)

		pMx = C * math.Sin(hMx)
		qMx =
			S*math.Cos(se.Mf.Rad(dMx)) - C*math.Cos(hMx)*math.Sin(se.Mf.Rad(dMx))
		rMx =
			S*math.Sin(se.Mf.Rad(dMx)) + C*math.Cos(hMx)*math.Cos(se.Mf.Rad(dMx))

		prMx = 0.01745329 * mu[1] * C * math.Cos(hMx)
		qpMx = 0.01745329 * (mu[1]*pMx*math.Sin(se.Mf.Rad(dMx)) - rMx*d[1])

		uMx = xMx - pMx
		vMx = yMx - qMx

		aMx = xpMx - prMx
		bMx = ypMx - qpMx

		nMx = aMx*aMx + bMx*bMx

		ppMx = -(uMx*aMx + vMx*bMx) / nMx
		tMx += ppMx
	}

	// ===================== Waktu maksimum gerhana =====================
	aaMx = t0 + tMx - deltaT/3600.0
	jdSolarMx := se.Mf.Floor(jde2+0.5) - 0.5 + (aaMx / 24.0)

	// ===================== Magnitude & Obskurasi =====================
	mm := math.Sqrt(uMx*uMx + vMx*vMx)
	l1p := l1Mx - rMx*tanf1
	l2p := l2Mx - rMx*tanf2

	mag := (l1p - mm) / (l1p + l2p)

	if mag <= 0 {
		return &SolarEclipseLocalResult{
			Ada: false, Keterangan: "Tidak terjadi gerhana", Besselian: bessel,
			Jenis: "TIDAK TERJADI GERHANA",
		}
	}

	nn := math.Sqrt(nMx)
	zz := (aMx*vMx - uMx*bMx) / (nn * l1p)
	tau := (l1p / nn) * math.Sqrt(1-zz*zz)

	rpMx := 2 * mm / (l1p + l2p)
	spMx := (l1p - l2p) / (l1p + l2p)

	yy := (spMx*spMx + rpMx*rpMx - 1) / (2 * rpMx * spMx)
	zp := (rpMx*rpMx - spMx*spMx + 1) / (2 * rpMx)

	var bb float64
	if yy < -1 {
		bb = math.Pi
	} else if yy > 1 {
		bb = 0.0
	} else {
		bb = math.Acos(yy)
	}

	var cc float64
	if zp < -1 {
		cc = math.Pi
	} else if zp > 1 {
		cc = 0.0
	} else {
		cc = math.Acos(zp)
	}

	obs :=
		((spMx*spMx*(bb-math.Sin(2*bb)/2) +
			(cc - math.Sin(2*cc)/2)) /
			math.Pi) *
			100.0

	// ===================== Jenis Gerhana =====================
	var jSE string

	if mag > 0.0 && mm > math.Abs(l2p) {
		jSE = "GERHANA MATAHARI SEBAGIAN"
	} else if mag > 0.0 && mm < math.Abs(l2p) && l2p < 0.0 {
		jSE = "GERHANA MATAHARI TOTAL"
	} else if mag > 0.0 && mm < math.Abs(l2p) && l2p > 0.0 {
		jSE = "GERHANA MATAHARI CINCIN"
	} else {
		jSE = "TIDAK TERJADI GERHANA"
	}

	mag3 := spMx
	if jSE == "GERHANA MATAHARI SEBAGIAN" {
		mag3 = mag
	}

	// // Hisab Kontak U2 dan U3
	// final double qq = (aMx * vMx - uMx * bMx) / (nn * l2p);
	// final double t2 = ((l2p / nn) * Math.sqrt(1 - qq * qq)).abs();
	// final double aU2 = aaMx - t2;
	// final double aU3 = aaMx + t2;
	// final double jdSolarU2 = Math.floor(jde2 + 0.5) - 0.5 + (aU2 / 24.0);
	// final double jdSolarU3 = Math.floor(jde2 + 0.5) - 0.5 + (aU3 / 24.0);

	// =====================
	// Hisab Kontak U2 dan U3
	// =====================

	var jdSolarU2 *float64
	var jdSolarU3 *float64

	if mm < math.Abs(l2p) {
		qq := (aMx*vMx - uMx*bMx) / (nn * l2p)

		inside := 1 - qq*qq

		if inside >= 0 {
			t2 := math.Abs((l2p / nn) * math.Sqrt(inside))

			aU2 := aaMx - t2
			aU3 := aaMx + t2

			jdSolarU2 = Ptr(math.Floor(jde2+0.5) - 0.5 + (aU2 / 24.0))

			jdSolarU3 = Ptr(math.Floor(jde2+0.5) - 0.5 + (aU3 / 24.0))
		}
	}

	// =======================
	// Hisab Kontak U1
	// =======================

	var jdSolarU1 float64

	t := 0.0
	var aaU1 float64
	var tU1 float64

	xU1 := 0.0
	yU1 := 0.0
	dU1 := 0.0
	muU1 := 0.0
	l1U1 := 0.0
	xpU1 := 0.0
	ypU1 := 0.0
	hU1 := 0.0
	pU1 := 0.0
	qU1 := 0.0
	rU1 := 0.0
	prU1 := 0.0
	qpU1 := 0.0
	uU1 := 0.0
	vU1 := 0.0
	aU1 := 0.0
	bU1 := 0.0
	nU1 := 0.0
	nnU1 := 0.0
	l1pU1 := 0.0
	mmU1 := 0.0
	ppU1 := 0.0

	// CATATAN: iterasi U1/U4 dimulai dari t = 0 ± tau (bukan tMx ± tau) — dipertahankan sesuai Dart.
	tU1 = t - tau

	for i := 0; i < 5; i++ {
		// CATATAN (port Java): `pi` lokal loop TS diganti nama `piL` (Java melarang shadowing variabel lokal `pi`).
		piL := math.Atan(0.99664719 * math.Tan(se.Mf.Rad(gLat)))
		s :=
			0.99664719*math.Sin(piL) + (elev/6378140)*math.Sin(se.Mf.Rad(gLat))
		c := math.Cos(piL) + (elev/6378140)*math.Cos(se.Mf.Rad(gLat))

		xU1 =
			x[0] +
				x[1]*tU1 +
				x[2]*tU1*tU1 +
				x[3]*tU1*tU1*tU1 +
				x[4]*tU1*tU1*tU1*tU1

		yU1 =
			y[0] +
				y[1]*tU1 +
				y[2]*tU1*tU1 +
				y[3]*tU1*tU1*tU1 +
				y[4]*tU1*tU1*tU1*tU1

		dU1 =
			d[0] +
				d[1]*tU1 +
				d[2]*tU1*tU1 +
				d[3]*tU1*tU1*tU1 +
				d[4]*tU1*tU1*tU1*tU1

		muU1 =
			mu[0] +
				mu[1]*tU1 +
				mu[2]*tU1*tU1 +
				mu[3]*tU1*tU1*tU1 +
				mu[4]*tU1*tU1*tU1*tU1

		l1U1 =
			l1[0] +
				l1[1]*tU1 +
				l1[2]*tU1*tU1 +
				l1[3]*tU1*tU1*tU1 +
				l1[4]*tU1*tU1*tU1*tU1

		// l2U1 =
		//     l2[0] +
		//     l2[1] * tU1 +
		//     l2[2] * tU1 * tU1 +
		//     l2[3] * tU1 * tU1 * tU1 +
		//     l2[4] * tU1 * tU1 * tU1 * tU1;

		xpU1 =
			x[1] +
				2*x[2]*tU1 +
				3*x[3]*tU1*tU1 +
				4*x[4]*tU1*tU1*tU1

		ypU1 =
			y[1] +
				2*y[2]*tU1 +
				3*y[3]*tU1*tU1 +
				4*y[4]*tU1*tU1*tU1

		hU1 = se.Mf.Rad(muU1 + gLon - 0.00417807*deltaT)
		pU1 = c * math.Sin(hU1)
		qU1 =
			s*math.Cos(se.Mf.Rad(dU1)) - c*math.Cos(hU1)*math.Sin(se.Mf.Rad(dU1))
		rU1 =
			s*math.Sin(se.Mf.Rad(dU1)) + c*math.Cos(hU1)*math.Cos(se.Mf.Rad(dU1))

		prU1 = 0.01745329 * mu[1] * c * math.Cos(hU1)
		qpU1 = 0.01745329 * (mu[1]*pU1*math.Sin(se.Mf.Rad(dU1)) - rU1*d[1])

		uU1 = xU1 - pU1
		vU1 = yU1 - qU1
		aU1 = xpU1 - prU1
		bU1 = ypU1 - qpU1

		nU1 = aU1*aU1 + bU1*bU1
		nnU1 = math.Sqrt(nU1)

		l1pU1 = l1U1 - rU1*tanf1
		mmU1 = (aU1*vU1 - uU1*bU1) / (nnU1 * l1pU1)
		ppU1 =
			-(uU1*aU1+vU1*bU1)/nU1 -
				(l1pU1/nnU1)*math.Sqrt(1-mmU1*mmU1)

		tU1 += ppU1
	}

	// CATATAN: koreksi ppU1 terakhir sudah ditambahkan ke tU1 di dalam loop, lalu ditambahkan lagi di sini
	// CATATAN: (dihitung dua kali) — dipertahankan sesuai Dart. Sama untuk U4.
	aaU1 = tU1 + ppU1 - deltaT/3600.0
	//jdSolarU1 = jde2.floorToDouble() + 0.5 + ((t0 + aaU1) / 24.0);
	jdSolarU1 = math.Floor(jde2+0.5) - 0.5 + ((t0 + aaU1) / 24.0)

	// =======================
	// Hisab Kontak U4
	// =======================

	var jdSolarU4 float64
	var aaU4 float64
	var tU4 float64

	xU4 := 0.0
	yU4 := 0.0
	dU4 := 0.0
	muU4 := 0.0
	l1U4 := 0.0
	xpU4 := 0.0
	ypU4 := 0.0
	hU4 := 0.0
	pU4 := 0.0
	qU4 := 0.0
	rU4 := 0.0
	prU4 := 0.0
	qpU4 := 0.0
	uU4 := 0.0
	vU4 := 0.0
	aU4 := 0.0
	bU4 := 0.0
	nU4 := 0.0
	nnU4 := 0.0
	l1pU4 := 0.0
	mmU4 := 0.0
	ppU4 := 0.0

	tU4 = t + tau

	for i := 0; i < 5; i++ {
		// CATATAN (port Java): `pi` lokal loop TS diganti nama `piL` (Java melarang shadowing variabel lokal `pi`).
		piL := math.Atan(0.99664719 * math.Tan(se.Mf.Rad(gLat)))
		s :=
			0.99664719*math.Sin(piL) + (elev/6378140)*math.Sin(se.Mf.Rad(gLat))
		c := math.Cos(piL) + (elev/6378140)*math.Cos(se.Mf.Rad(gLat))

		xU4 =
			x[0] +
				x[1]*tU4 +
				x[2]*tU4*tU4 +
				x[3]*tU4*tU4*tU4 +
				x[4]*tU4*tU4*tU4*tU4

		yU4 =
			y[0] +
				y[1]*tU4 +
				y[2]*tU4*tU4 +
				y[3]*tU4*tU4*tU4 +
				y[4]*tU4*tU4*tU4*tU4

		dU4 =
			d[0] +
				d[1]*tU4 +
				d[2]*tU4*tU4 +
				d[3]*tU4*tU4*tU4 +
				d[4]*tU4*tU4*tU4*tU4

		muU4 =
			mu[0] +
				mu[1]*tU4 +
				mu[2]*tU4*tU4 +
				mu[3]*tU4*tU4*tU4 +
				mu[4]*tU4*tU4*tU4*tU4

		l1U4 =
			l1[0] +
				l1[1]*tU4 +
				l1[2]*tU4*tU4 +
				l1[3]*tU4*tU4*tU4 +
				l1[4]*tU4*tU4*tU4*tU4

		// l2U4 =
		//     l2[0] +
		//     l2[1] * tU4 +
		//     l2[2] * tU4 * tU4 +
		//     l2[3] * tU4 * tU4 * tU4 +
		//     l2[4] * tU4 * tU4 * tU4 * tU4;

		xpU4 =
			x[1] +
				2*x[2]*tU4 +
				3*x[3]*tU4*tU4 +
				4*x[4]*tU4*tU4*tU4

		ypU4 =
			y[1] +
				2*y[2]*tU4 +
				3*y[3]*tU4*tU4 +
				4*y[4]*tU4*tU4*tU4

		hU4 = se.Mf.Rad(muU4 + gLon - 0.00417807*deltaT)
		pU4 = c * math.Sin(hU4)
		qU4 =
			s*math.Cos(se.Mf.Rad(dU4)) - c*math.Cos(hU4)*math.Sin(se.Mf.Rad(dU4))
		rU4 =
			s*math.Sin(se.Mf.Rad(dU4)) + c*math.Cos(hU4)*math.Cos(se.Mf.Rad(dU4))

		prU4 = 0.01745329 * mu[1] * c * math.Cos(hU4)
		qpU4 = 0.01745329 * (mu[1]*pU4*math.Sin(se.Mf.Rad(dU4)) - rU4*d[1])

		uU4 = xU4 - pU4
		vU4 = yU4 - qU4
		aU4 = xpU4 - prU4
		bU4 = ypU4 - qpU4

		nU4 = aU4*aU4 + bU4*bU4
		nnU4 = math.Sqrt(nU4)
		l1pU4 = l1U4 - rU4*tanf1
		mmU4 = (aU4*vU4 - uU4*bU4) / (nnU4 * l1pU4)

		ppU4 =
			-(uU4*aU4+vU4*bU4)/nU4 +
				(l1pU4/nnU4)*math.Sqrt(1-mmU4*mmU4)

		tU4 += ppU4
	}

	aaU4 = tU4 + ppU4 - deltaT/3600.0
	jdSolarU4 = math.Floor(jde2+0.5) - 0.5 + ((t0 + aaU4) / 24.0)

	durG := (jdSolarU4 - jdSolarU1) * 24.0

	var durT *float64
	if jdSolarU2 != nil && jdSolarU3 != nil {
		durT = Ptr((*jdSolarU3 - *jdSolarU2) * 24.0)
	}

	//double durT = (jdSolarU3 - jdSolarU2) * 24.0;

	// Hisab Azimuth tiap kontak
	azmU1 := se.Sn.SunTopocentricAzimuth(jdSolarU1, 0.0, gLon, gLat, elev)

	var azmU2 *float64
	if jdSolarU2 != nil {
		azmU2 = Ptr(se.Sn.SunTopocentricAzimuth(*jdSolarU2, 0.0, gLon, gLat, elev))
	}

	azmMx := se.Sn.SunTopocentricAzimuth(jdSolarMx, 0.0, gLon, gLat, elev)

	var azmU3 *float64
	if jdSolarU3 != nil {
		azmU3 = Ptr(se.Sn.SunTopocentricAzimuth(*jdSolarU3, 0.0, gLon, gLat, elev))
	}

	azmU4 := se.Sn.SunTopocentricAzimuth(jdSolarU4, 0.0, gLon, gLat, elev)

	// Hisab Altitude tiap kontak
	altU1 := se.Sn.SunTopocentricAltitude(jdSolarU1, 0.0, gLon, gLat, elev, pres, temp, "htc")

	var altU2 *float64
	if jdSolarU2 != nil {
		altU2 = Ptr(se.Sn.SunTopocentricAltitude(*jdSolarU2, 0.0, gLon, gLat, elev, pres, temp, "htc"))
	}

	altMx := se.Sn.SunTopocentricAltitude(jdSolarMx, 0.0, gLon, gLat, elev, pres, temp, "htc")

	var altU3 *float64
	if jdSolarU3 != nil {
		altU3 = Ptr(se.Sn.SunTopocentricAltitude(*jdSolarU3, 0.0, gLon, gLat, elev, pres, temp, "htc"))
	}

	altU4 := se.Sn.SunTopocentricAltitude(jdSolarU4, 0.0, gLon, gLat, elev, pres, temp, "htc")

	// ================== Data matahari saat maximum=====================
	raS := se.Sn.SunGeocentricRightAscension(jdSolarMx, 0)
	dcS := se.Sn.SunGeocentricDeclination(jdSolarMx, 0)
	sdS := se.Sn.SunGeocentricSemidiameter(jdSolarMx, 0)
	hpS := se.Sn.SunEquatorialHorizontalParallax(jdSolarMx, 0)

	// ================== Data bulan saat maximum=====================
	raM := se.Mo.MoonGeocentricRightAscension(jdSolarMx, 0)
	dcM := se.Mo.MoonGeocentricDeclination(jdSolarMx, 0)
	sdM := se.Mo.MoonGeocentricSemidiameter(jdSolarMx, 0)
	hpM := se.Mo.MoonEquatorialHorizontalParallax(jdSolarMx, 0)

	// Hitung deltaT dalam hari untuk konversi TD -> UT
	deltaTDaysBase := 0.0
	if bessel.DeltaT != nil {
		deltaTDaysBase = *bessel.DeltaT
	}
	deltaTDays := deltaTDaysBase / 86400.0

	var u2TD, u3TD *float64
	if jdSolarU2 != nil {
		u2TD = Ptr(*jdSolarU2 + deltaTDays)
	}
	if jdSolarU3 != nil {
		u3TD = Ptr(*jdSolarU3 + deltaTDays)
	}

	return &SolarEclipseLocalResult{
		Ada:        true,
		Keterangan: "Ada gerhana",
		Besselian:  bessel,

		// === WAKTU TD (UT + deltaT) ===
		U1TD: Ptr(jdSolarU1 + deltaTDays), // ✅ UT + deltaT = TD
		U2TD: u2TD,
		MxTD: Ptr(jdSolarMx + deltaTDays),
		U3TD: u3TD,
		U4TD: Ptr(jdSolarU4 + deltaTDays),

		// === WAKTU UT (sudah terkoreksi deltaT) ===
		U1UT: Ptr(jdSolarU1),
		U2UT: jdSolarU2,
		MxUT: Ptr(jdSolarMx),
		U3UT: jdSolarU3,
		U4UT: Ptr(jdSolarU4),

		// === ALTITUDE & AZIMUTH ===
		AltU1: Ptr(altU1),
		AltU2: altU2,
		AltMx: Ptr(altMx),
		AltU3: altU3,
		AltU4: Ptr(altU4),
		AzmU1: Ptr(azmU1),
		AzmU2: azmU2,
		AzmMx: Ptr(azmMx),
		AzmU3: azmU3,
		AzmU4: Ptr(azmU4),

		// === EPHEMERIS (DIPISAH) ===
		SunEphemeris:  &EclipseEphemerisBody{Ra: Ptr(raS / 15), Dec: Ptr(dcS), Sd: Ptr(sdS), Hp: Ptr(hpS)},
		MoonEphemeris: &EclipseEphemerisBody{Ra: Ptr(raM / 15), Dec: Ptr(dcM), Sd: Ptr(sdM), Hp: Ptr(hpM)},

		// === PARAMETER ===
		Magnitude:       Ptr(mag3),
		Obscuration:     Ptr(obs),
		Jenis:           jSE,
		DurasiGerhana:   Ptr(durG),
		DurasiTotalitas: durT,
	}
}
