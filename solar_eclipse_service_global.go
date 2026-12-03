package persistimes

import (
	"math"
	"strings"
)

//GERHANA MATAHARI GLOBAL

// SolarEclipseGlobal: gerhana Matahari global (kontak P1–P4, U1–U4, C1–C2, jalur sentral); nil bila tidak ada
// gerhana.
func (se *SolarEclipseService) SolarEclipseGlobal(blnH, thnH int) *SolarEclipseGlobalResult {
	// 🔴 CEK DULU APAKAH ADA GERHANA
	bessel := se.SBesselian(blnH, thnH)

	if bessel == nil || !bessel.IsValid() {
		return nil
	}

	// ===================== Data Besselian =====================
	t0 := *bessel.T0
	dt := *bessel.DeltaT
	jde2 := *bessel.Jde
	x := bessel.X
	y := bessel.Y
	d := bessel.D
	mu := bessel.Mu
	l1 := bessel.L1
	l2 := bessel.L2
	tanf1 := *bessel.Tanf1
	tanf2 := *bessel.Tanf2

	xMx := 0.0
	yMx := 0.0
	dMx := 0.0
	muMx := 0.0
	xpMx := 0.0
	ypMx := 0.0

	var mbMx float64
	msMx := 0.0
	var nbMx float64
	var nsMx float64

	tuMx := 0.0
	tMx := 0.0
	var mXTD float64
	var mXUT float64

	tMx += tuMx

	for i := 1; i <= 7; i++ {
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

		mbMx = se.Mf.Mod(se.Mf.Deg(math.Atan2(yMx, xMx)), 360.0)
		msMx = SafeMath.Sqrt(xMx*xMx + yMx*yMx)

		nbMx = se.Mf.Mod(se.Mf.Deg(math.Atan2(ypMx, xpMx)), 360.0)
		nsMx = SafeMath.Sqrt(xpMx*xpMx + ypMx*ypMx)

		tuMx = -SafeMath.SafeDiv(msMx*math.Cos(se.Mf.Rad(mbMx-nbMx)), nsMx, 0.0)
		tMx += tuMx
	}

	mXTD = se.Mf.Mod(t0+tMx, 24.0)
	mXUT = se.Mf.Mod(t0+tMx-dt/3600.0, 24.0)

	// ==========================
	// Tipe, Jenis, Durasi Gerhana
	// ==========================

	// CATATAN: l1/l2 saat puncak dievaluasi pada tuMx (koreksi iterasi terakhir, ≈ 0), bukan tMx — sesuai Dart.
	l1Mx :=
		l1[0] +
			l1[1]*tuMx +
			l1[2]*tuMx*tuMx +
			l1[3]*tuMx*tuMx*tuMx +
			l1[4]*tuMx*tuMx*tuMx*tuMx

	l2Mx :=
		l2[0] +
			l2[1]*tuMx +
			l2[2]*tuMx*tuMx +
			l2[3]*tuMx*tuMx*tuMx +
			l2[4]*tuMx*tuMx*tuMx*tuMx

	var jse string // Java: String jse = null; selalu diisi di semua cabang

	if msMx < 0.9972 {
		if l2Mx < 0 {
			jse = "Sentral Total"
		} else if l2Mx > 0.0047 {
			jse = "Sentral Cincin"
		} else {
			jse = "Sentral Hybrid"
		}
		// CATATAN: msMx tepat 0.9972 jatuh ke cabang "Tidak ada gerhana"; cabang terakhir di bawah bisa memberi
		// CATATAN: jenis "" namun tetap `ada: true` bila magnitudo > 0 — sesuai Dart.
	} else if msMx > 0.9972 {
		if l2Mx < 0 && msMx < (math.Abs(l2Mx)+0.9972) {
			jse = "Non Sentral Total"
		} else if l2Mx > 0 && msMx < (math.Abs(l2Mx)+0.9972) {
			jse = "Non Sentral Cincin"
		} else if msMx < (math.Abs(l2Mx) + 1.5433) {
			jse = "Non Sentral Sebagian"
		} else {
			jse = ""
		}
	} else {
		jse = "Tidak ada gerhana"
	}

	// ==========================
	// Koordinat puncak gerhana
	// ==========================

	a := 6378137.0
	b := 6356752.0
	f := (a - b) / a
	e2 := (2 * f) - (f * f)

	ba := b / a
	ab := a / b

	// CATATAN: rumus baku memakai cos²(d); Dart memakai cos(d) — dipertahankan.
	rho0 := SafeMath.Sqrt(1 - e2*math.Cos(se.Mf.Rad(dMx)))
	d1Mx := se.Mf.Deg(
		math.Atan(
			SafeMath.SafeDiv(math.Sin(se.Mf.Rad(dMx)), (math.Cos(se.Mf.Rad(dMx)) * ba), 0.0)))

	y1Mx := SafeMath.SafeDiv(yMx, rho0, 0.0)
	m1Mx := SafeMath.Sqrt(xMx*xMx + y1Mx*y1Mx)
	y2Mx := SafeMath.SafeDiv(y1Mx, m1Mx, 0.0)

	bBig := SafeMath.Sqrt(
		math.Max(0.0, 1-xMx*xMx-y1Mx*y1Mx))

	var pi1Mx float64
	if msMx < 0.9972 {
		pi1Mx = se.Mf.Deg(
			SafeMath.Asin(
				y1Mx*math.Cos(se.Mf.Rad(d1Mx)) + bBig*math.Sin(se.Mf.Rad(d1Mx))))
	} else {
		pi1Mx = se.Mf.Deg(SafeMath.Asin(y2Mx * math.Cos(se.Mf.Rad(d1Mx))))
	}

	piMx := se.Mf.Deg(
		math.Atan(ab * math.Tan(se.Mf.Rad(pi1Mx)))) //Lintang

	var x2Mx float64
	if msMx < 0.9972 {
		x2Mx = -y1Mx*math.Sin(se.Mf.Rad(d1Mx)) + bBig*math.Cos(se.Mf.Rad(d1Mx))
	} else {
		x2Mx = -y1Mx * math.Sin(se.Mf.Rad(d1Mx))
	}

	haMx := se.Mf.Mod(se.Mf.Deg(math.Atan2(xMx, x2Mx)), 360.0)

	calc := haMx - muMx + (0.004178 * dt)
	var ldMx float64 //bujur
	if calc > 180 {
		ldMx = calc - 360
	} else if calc < -180 {
		ldMx = calc + 360
	} else {
		ldMx = calc
	}

	// ==========================
	l1pMx := l1Mx - bBig*tanf1
	l2pMx := l2Mx - bBig*tanf2

	pp := se.Mf.Rad(mu[1])

	aa := ypMx - pp*xMx*math.Sin(se.Mf.Rad(dMx))

	bb := xpMx + pp*yMx*math.Sin(se.Mf.Rad(dMx))

	cc := bb - pp*bBig*math.Cos(se.Mf.Rad(dMx))

	ns1 := SafeMath.Sqrt(cc*cc + aa*aa)

	dur := SafeMath.SafeDiv(se.Mf.Abs(7200*l2pMx), ns1, 0.0) / 3600.0

	// ==========================
	// Azimuth & Altitude puncak gerhana
	// ==========================

	altMx := se.Mf.Deg(
		SafeMath.Asin(
			math.Sin(se.Mf.Rad(piMx))*math.Sin(se.Mf.Rad(dMx)) +
				math.Cos(se.Mf.Rad(piMx))*
					math.Cos(se.Mf.Rad(dMx))*
					math.Cos(se.Mf.Rad(haMx))))

	azmMx := se.Mf.Mod(
		se.Mf.Deg(
			math.Atan2(
				math.Sin(se.Mf.Rad(haMx)),
				math.Cos(se.Mf.Rad(haMx))*math.Sin(se.Mf.Rad(piMx))-
					math.Tan(se.Mf.Rad(dMx))*math.Cos(se.Mf.Rad(piMx))))+
			180,
		360.0)

	// ==========================
	// Magnitudo gerhana
	// ==========================

	rho := SafeMath.SafeDiv(msMx, m1Mx, 0.0)

	ddd := msMx - rho

	mag1 := SafeMath.SafeDiv(l1pMx-l2pMx, l1pMx+l2pMx, 0.0)

	mag2 := SafeMath.SafeDiv(l1Mx-ddd, l1Mx+l2Mx, 0.0)

	mag := mag2
	if msMx < 0.9972 {
		mag = mag1
	}

	if mag <= 0 {
		return &SolarEclipseGlobalResult{
			Ada: false, Keterangan: nil, Besselian: bessel,
			Jenis: jse,
		}
	}
	// ==========================
	// Lebar gerhana
	// ==========================

	kk := SafeMath.Sqrt(
		bBig*bBig + math.Pow(SafeMath.SafeDiv((xMx*cc+yMx*aa), ns1, 0.0), 2.0))

	wd := se.Mf.Abs(SafeMath.SafeDiv(12756*l2pMx, kk, 0.0))

	// ==========================
	// Obskurasi (belum)
	// ==========================

	jdSolarEclipseMxTD := se.Mf.Floor(jde2-0.5) + 0.5 + mXTD/24.0

	jdSolarEclipseMxUT := se.Mf.Floor(jde2-0.5) + 0.5 + mXUT/24.0

	//Data MATAHARI DAN BULAN SAAT PUNCAK GERHANA
	//(ra: raS / 15, dec: dcS, sd: sdS, hp: hpS),

	raS := se.Sn.SunGeocentricRightAscension(jdSolarEclipseMxTD, 0)
	dcS := se.Sn.SunGeocentricDeclination(jdSolarEclipseMxTD, 0)
	sdS := se.Sn.SunGeocentricSemidiameter(jdSolarEclipseMxTD, 0)
	hpS := se.Sn.SunEquatorialHorizontalParallax(jdSolarEclipseMxTD, 0)

	raM := se.Mo.MoonGeocentricRightAscension(jdSolarEclipseMxTD, 0)
	dcM := se.Mo.MoonGeocentricDeclination(jdSolarEclipseMxTD, 0)
	sdM := se.Mo.MoonGeocentricSemidiameter(jdSolarEclipseMxTD, 0)
	hpM := se.Mo.MoonEquatorialHorizontalParallax(jdSolarEclipseMxTD, 0)

	central := msMx < 0.9972

	// CATATAN (port Java): variabel kontak P/U/C (nullable) dan blok hisab tiap kontak dipindah ke kelas
	// GlobalContacts agar method tidak melampaui batas 64 KB bytecode JVM. Urutan operasi tidak berubah.
	g := &solarEclipseGlobalContacts{se: se, t0: t0, dt: dt, jde2: jde2, x: x, y: y, d: d, mu: mu, l1: l1, l2: l2, e2: e2, ba: ba, ab: ab}

	if central {
		//KONTAK P1 & P4
		g.contactP1P4()

		//KONTAK P2 & P3
		g.contactP2P3()

		//KONTAK U1, U2, U3, U4
		g.contactU1()
		g.contactU2()
		g.contactU3()
		g.contactU4()

		g.contactC1()
		g.contactC2()
	} else {
		// hanya P1 dan P4
		// CATATAN (port Java): blok Dart/TS di cabang ini identik baris per baris dengan blok P1 & P4 di cabang
		// sentral, sehingga memakai method yang sama.
		g.contactP1P4()
	}

	//Durasi keseluruhan Gerhana
	//final double dur2 = 0;

	//KESIMPULAN

	isPartial := strings.Contains(strings.ToLower(jse), "sebagian")

	var durasiTotalitas, lebar *float64
	if !isPartial {
		durasiTotalitas = Ptr(dur)
		lebar = Ptr(wd)
	}

	return &SolarEclipseGlobalResult{
		Ada:        true,
		Keterangan: Ptr("Ada gerhana"),
		Besselian:  bessel,
		// === WAKTU TD ===
		P1TD: g.jdSolarEclipseP1TD,
		U1TD: g.jdSolarEclipseU1TD,
		C1TD: g.jdSolarEclipseC1TD,
		U2TD: g.jdSolarEclipseU2TD,
		P2TD: g.jdSolarEclipseP2TD,
		MxTD: Ptr(jdSolarEclipseMxTD),
		P3TD: g.jdSolarEclipseP3TD,
		U3TD: g.jdSolarEclipseU3TD,
		C2TD: g.jdSolarEclipseC2TD,
		U4TD: g.jdSolarEclipseU4TD,
		P4TD: g.jdSolarEclipseP4TD,

		// === WAKTU UT ===
		P1UT: g.jdSolarEclipseP1UT,
		U1UT: g.jdSolarEclipseU1UT,
		C1UT: g.jdSolarEclipseC1UT,
		U2UT: g.jdSolarEclipseU2UT,
		P2UT: g.jdSolarEclipseP2UT,
		MxUT: Ptr(jdSolarEclipseMxUT),
		P3UT: g.jdSolarEclipseP3UT,
		U3UT: g.jdSolarEclipseU3UT,
		C2UT: g.jdSolarEclipseC2UT,
		U4UT: g.jdSolarEclipseU4UT,
		P4UT: g.jdSolarEclipseP4UT,

		// === LONGITUDE ===
		LonP1: g.ldP1,
		LonU1: g.ldU1,
		LonC1: g.ldC1,
		LonU2: g.ldU2,
		LonP2: g.ldP2,
		LonMx: Ptr(ldMx),
		LonP3: g.ldP3,
		LonU3: g.ldU3,
		LonC2: g.ldC2,
		LonU4: g.ldU4,
		LonP4: g.ldP4,

		// === LATITUDE ===
		LatP1: g.piP1,
		LatU1: g.piU1,
		LatC1: g.piC1,
		LatU2: g.piU2,
		LatP2: g.piP2,
		LatMx: Ptr(piMx),
		LatP3: g.piP3,
		LatU3: g.piU3,
		LatC2: g.piC2,
		LatU4: g.piU4,
		LatP4: g.piP4,

		// === AZIMUTH ===
		AzmP1: g.azmP1,
		AzmU1: g.azmU1,
		AzmC1: g.azmC1,
		AzmU2: g.azmU2,
		AzmP2: g.azmP2,
		AzmMx: Ptr(azmMx),
		AzmP3: g.azmP3,
		AzmU3: g.azmU3,
		AzmC2: g.azmC2,
		AzmU4: g.azmU4,
		AzmP4: g.azmP4,

		// === ALTITUDE ===
		AltP1: g.altP1,
		AltU1: g.altU1,
		AltC1: g.altC1,
		AltU2: g.altU2,
		AltP2: g.altP2,
		AltMx: Ptr(altMx),
		AltP3: g.altP3,
		AltU3: g.altU3,
		AltC2: g.altC2,
		AltU4: g.altU4,
		AltP4: g.altP4,

		// === PARAMETER GERHANA ===
		Magnitude:       Ptr(mag),
		Jenis:           jse,
		DurasiTotalitas: durasiTotalitas,
		Lebar:           lebar,

		// === EPHEMERIS (DIPISAH) ===
		SunEphemeris:  &EclipseEphemerisBodyGlobal{Ra: Ptr(raS / 15), Dec: Ptr(dcS), Sd: Ptr(sdS), Hp: Ptr(hpS)},
		MoonEphemeris: &EclipseEphemerisBodyGlobal{Ra: Ptr(raM / 15), Dec: Ptr(dcM), Sd: Ptr(sdM), Hp: Ptr(hpM)},
	}
}
