package persistimes

import "math"

// LunarEclipseService: hisab gerhana Bulan dengan elemen Besselian (port LunarEclipseService Dart).
//
// Nilai nol siap dipakai: var svc persistimes.LunarEclipseService. Sn dan Mo bercache, sehingga satu nilai tidak
// aman dipakai bersamaan dari beberapa goroutine.
type LunarEclipseService struct {
	JulDay JulianDay
	DyTme  DynamicalTime

	Sn SunFunction
	Mf MathFunction
	Mo MoonFunction
}

// LBesselian: elemen Besselian gerhana Bulan untuk bulan Hijriah blnH/thnH; nil bila tidak ada.
func (s *LunarEclipseService) LBesselian(blnH, thnH int) *LunarBesselianResult {
	mf := s.Mf
	sn := &s.Sn
	mo := &s.Mo

	jdEclipse1 := mo.JdeEclipseModified(blnH, thnH, 2)
	if jdEclipse1 <= 0 {
		return nil
	}

	jdEclipse2 :=
		mf.Floor(jdEclipse1) + dartRound((jdEclipse1-mf.Floor(jdEclipse1))*24)/24.0

	t0 := mf.Mod(dartRound(((jdEclipse2+0.5)-mf.Floor(jdEclipse2+0.5))*24), 24.0)

	dT := s.DyTme.DeltaT(jdEclipse2)

	// ---------------- Data Matahari ----------------
	aRsM2 := sn.SunGeocentricRightAscension(jdEclipse2-2.0/24, 0)
	aRsM1 := sn.SunGeocentricRightAscension(jdEclipse2-1.0/24, 0)
	aRs00 := sn.SunGeocentricRightAscension(jdEclipse2, 0)
	aRsP1 := sn.SunGeocentricRightAscension(jdEclipse2+1.0/24, 0)
	aRsP2 := sn.SunGeocentricRightAscension(jdEclipse2+2.0/24, 0)

	dsM2 := sn.SunGeocentricDeclination(jdEclipse2-2.0/24, 0)
	dsM1 := sn.SunGeocentricDeclination(jdEclipse2-1.0/24, 0)
	ds00 := sn.SunGeocentricDeclination(jdEclipse2, 0)
	dsP1 := sn.SunGeocentricDeclination(jdEclipse2+1.0/24, 0)
	dsP2 := sn.SunGeocentricDeclination(jdEclipse2+2.0/24, 0)

	ssM2 := sn.SunGeocentricSemidiameter(jdEclipse2-2.0/24, 0)
	ssM1 := sn.SunGeocentricSemidiameter(jdEclipse2-1.0/24, 0)
	ss00 := sn.SunGeocentricSemidiameter(jdEclipse2, 0)
	ssP1 := sn.SunGeocentricSemidiameter(jdEclipse2+1.0/24, 0)
	ssP2 := sn.SunGeocentricSemidiameter(jdEclipse2+2.0/24, 0)

	hpsM2 := sn.SunEquatorialHorizontalParallax(jdEclipse2-2.0/24, 0)
	hpsM1 := sn.SunEquatorialHorizontalParallax(jdEclipse2-1.0/24, 0)
	hps00 := sn.SunEquatorialHorizontalParallax(jdEclipse2, 0)
	hpsP1 := sn.SunEquatorialHorizontalParallax(jdEclipse2+1.0/24, 0)
	hpsP2 := sn.SunEquatorialHorizontalParallax(jdEclipse2+2.0/24, 0)

	// ---------------- Data Bulan ----------------
	aRmM2 := mo.MoonGeocentricRightAscension(jdEclipse2-2.0/24, 0)
	aRmM1 := mo.MoonGeocentricRightAscension(jdEclipse2-1.0/24, 0)
	aRm00 := mo.MoonGeocentricRightAscension(jdEclipse2, 0)
	aRmP1 := mo.MoonGeocentricRightAscension(jdEclipse2+1.0/24, 0)
	aRmP2 := mo.MoonGeocentricRightAscension(jdEclipse2+2.0/24, 0)

	dmM2 := mo.MoonGeocentricDeclination(jdEclipse2-2.0/24, 0)
	dmM1 := mo.MoonGeocentricDeclination(jdEclipse2-1.0/24, 0)
	dm00 := mo.MoonGeocentricDeclination(jdEclipse2, 0)
	dmP1 := mo.MoonGeocentricDeclination(jdEclipse2+1.0/24, 0)
	dmP2 := mo.MoonGeocentricDeclination(jdEclipse2+2.0/24, 0)

	smM2 := mo.MoonGeocentricSemidiameter(jdEclipse2-2.0/24, 0)
	smM1 := mo.MoonGeocentricSemidiameter(jdEclipse2-1.0/24, 0)
	sm00 := mo.MoonGeocentricSemidiameter(jdEclipse2, 0)
	smP1 := mo.MoonGeocentricSemidiameter(jdEclipse2+1.0/24, 0)
	smP2 := mo.MoonGeocentricSemidiameter(jdEclipse2+2.0/24, 0)

	muM2 := mo.MoonGeocentricGreenwichHourAngle(jdEclipse2-2.0/24, 0)
	muM1 := mo.MoonGeocentricGreenwichHourAngle(jdEclipse2-1.0/24, 0)
	mu00 := mo.MoonGeocentricGreenwichHourAngle(jdEclipse2, 0)
	muP1 := mo.MoonGeocentricGreenwichHourAngle(jdEclipse2+1.0/24, 0)
	muP2 := mo.MoonGeocentricGreenwichHourAngle(jdEclipse2+2.0/24, 0)

	hpmM2 := mo.MoonEquatorialHorizontalParallax(jdEclipse2-2.0/24, 0)
	hpmM1 := mo.MoonEquatorialHorizontalParallax(jdEclipse2-1.0/24, 0)
	hpm00 := mo.MoonEquatorialHorizontalParallax(jdEclipse2, 0)
	hpmP1 := mo.MoonEquatorialHorizontalParallax(jdEclipse2+1.0/24, 0)
	hpmP2 := mo.MoonEquatorialHorizontalParallax(jdEclipse2+2.0/24, 0)

	// -----Transformasi Equatorial ke Rektangular/Kartesius 3d: (x,y,z)-----
	aM2 := mf.Mod(aRsM2+180, 360)
	aM1 := mf.Mod(aRsM1+180, 360)
	a00 := mf.Mod(aRs00+180, 360)
	aP1 := mf.Mod(aRsP1+180, 360)
	aP2 := mf.Mod(aRsP2+180, 360)

	dM2 := -dsM2
	dM1 := -dsM1
	d00 := -ds00
	dP1 := -dsP1
	dP2 := -dsP2

	eM2 := s.e(aRmM2, aM2, dM2)
	eM1 := s.e(aRmM1, aM1, dM1)
	e00 := s.e(aRm00, a00, d00)
	eP1 := s.e(aRmP1, aP1, dP1)
	eP2 := s.e(aRmP2, aP2, dP2)

	f1M2 := s.f1(hpmM2, hpsM2, ssM2)
	f1M1 := s.f1(hpmM1, hpsM1, ssM1)
	f100 := s.f1(hpm00, hps00, ss00)
	f1P1 := s.f1(hpmP1, hpsP1, ssP1)
	f1P2 := s.f1(hpmP2, hpsP2, ssP2)

	f2M2 := s.f2(hpmM2, hpsM2, ssM2)
	f2M1 := s.f2(hpmM1, hpsM1, ssM1)
	f200 := s.f2(hpm00, hps00, ss00)
	f2P1 := s.f2(hpmP1, hpsP1, ssP1)
	f2P2 := s.f2(hpmP2, hpsP2, ssP2)

	xM2 := s.x(aRmM2, aM2, dmM2)
	xM1 := s.x(aRmM1, aM1, dmM1)
	x00 := s.x(aRm00, a00, dm00)
	xP1 := s.x(aRmP1, aP1, dmP1)
	xP2 := s.x(aRmP2, aP2, dmP2)

	yM2 := s.y(dmM2, dM2, eM2)
	yM1 := s.y(dmM1, dM1, eM1)
	y00 := s.y(dm00, d00, e00)
	yP1 := s.y(dmP1, dP1, eP1)
	yP2 := s.y(dmP2, dP2, eP2)

	return &LunarBesselianResult{
		Jde:    jdEclipse2,
		DeltaT: dT,
		T0:     t0,
		X:      s.i5(xM2, xM1, x00, xP1, xP2),
		Y:      s.i5(yM2, yM1, y00, yP1, yP2),
		D:      s.i5(dM2, dM1, d00, dP1, dP2),
		F1:     s.i5(f1M2, f1M1, f100, f1P1, f1P2),
		F2:     s.i5(f2M2, f2M1, f200, f2P1, f2P2),
		Sm:     s.i5(smM2, smM1, sm00, smP1, smP2),
		Mu:     s.i5(muM2, muM1, mu00, muP1, muP2),
		Hp:     s.i5(hpmM2, hpmM1, hpm00, hpmP1, hpmP2),
		Dm:     s.i5(dmM2, dmM1, dm00, dmP1, dmP2),
	}
}

// Fungsi bantu LBesselian (closure lokal di TS).

func (s *LunarEclipseService) e(aRm, a, d float64) float64 {
	return 0.25 * (aRm - a) * math.Sin(s.Mf.Rad(2*d)) * math.Sin(s.Mf.Rad(aRm-a))
}

func (*LunarEclipseService) f1(hpm, hps, ss float64) float64 {
	return 1.01*hpm + hps + ss
}

func (*LunarEclipseService) f2(hpm, hps, ss float64) float64 {
	return 1.01*hpm + hps - ss
}

func (s *LunarEclipseService) x(aRm, a, dm float64) float64 {
	return (aRm - a) * math.Cos(s.Mf.Rad(dm))
}

func (*LunarEclipseService) y(dm, d, e float64) float64 {
	return dm - d + e
}

func (s *LunarEclipseService) i5(m2, m1, z0, p1, p2 float64) []float64 {
	mf := s.Mf
	return []float64{
		mf.Interp5(m2, m1, z0, p1, p2, 0),
		mf.Interp5(m2, m1, z0, p1, p2, 1),
		mf.Interp5(m2, m1, z0, p1, p2, 2),
		mf.Interp5(m2, m1, z0, p1, p2, 3),
		mf.Interp5(m2, m1, z0, p1, p2, 4),
	}
}

// lunarEclipseContacts: hasil iterasi tengah gerhana yang identik di Dart lunarEclipseLocal & lunarEclipseGlobal.
type lunarEclipseContacts struct {
	p1, u1, u2          *float64
	mx                  float64
	u3, u4, p4          *float64
	durP, durU, durT    *float64
	magPen              float64
	magUmb              *float64
	radPen              float64
	radUmb              *float64
	hasUmbral, hasTotal bool
}

// contacts: bagian "ITERASI TENGAH GERHANA" s.d. "MAGNITUDE" yang identik (baris per baris) di Dart
// lunarEclipseLocal & lunarEclipseGlobal; nil bila tidak ada gerhana.
func (s *LunarEclipseService) contacts(bessel *LunarBesselianResult) *lunarEclipseContacts {
	mf := s.Mf

	dt := bessel.DeltaT
	jdE2 := bessel.Jde
	t0 := bessel.T0

	x := bessel.X
	y := bessel.Y
	f1c := bessel.F1
	f2c := bessel.F2
	smc := bessel.Sm

	t := 0.0
	tx := 0.0

	// TS memakai `number | null` (selalu terisi karena loop berjalan 3 kali).
	xVal := 0.0
	yVal := 0.0
	xDer := 0.0
	yDer := 0.0
	f1 := 0.0
	f2 := 0.0
	sm := 0.0

	// =====================================
	// ITERASI TENGAH GERHANA
	// =====================================

	for range 3 {
		t += tx

		t2 := t * t
		t3 := t2 * t
		t4 := t2 * t2

		xVal = x[0] + x[1]*t + x[2]*t2 + x[3]*t3 + x[4]*t4
		yVal = y[0] + y[1]*t + y[2]*t2 + y[3]*t3 + y[4]*t4

		xDer = x[1] + 2*x[2]*t + 3*x[3]*t2 + 4*x[4]*t3
		yDer = y[1] + 2*y[2]*t + 3*y[3]*t2 + 4*y[4]*t3

		f1 = f1c[0] + f1c[1]*t + f1c[2]*t2 + f1c[3]*t3 + f1c[4]*t4
		f2 = f2c[0] + f2c[1]*t + f2c[2]*t2 + f2c[3]*t3 + f2c[4]*t4
		sm = smc[0] + smc[1]*t + smc[2]*t2 + smc[3]*t3 + smc[4]*t4

		n2 := xDer*xDer + yDer*yDer
		if n2 == 0.0 {
			return nil
		}

		tx = -(xVal*xDer + yVal*yDer) / n2
	}

	n := math.Sqrt(xDer*xDer + yDer*yDer)
	if n == 0.0 {
		return nil
	}

	d := math.Sqrt(xVal*xVal + yVal*yVal)

	l1 := f1 + sm
	l2 := f2 + sm
	l3 := f2 - sm

	testP := l1*l1 - d*d
	if testP <= 0 {
		return nil
	}

	testU := l2*l2 - d*d
	testT := l3*l3 - d*d

	hasUmbral := testU > 0
	hasTotal := testT > 0

	var tm1, tm2, tm3 *float64
	if testP > 0 {
		tm1 = Ptr(math.Sqrt(testP) / n)
	}
	if hasUmbral {
		tm2 = Ptr(math.Sqrt(testU) / n)
	}
	if hasTotal {
		tm3 = Ptr(math.Sqrt(testT) / n)
	}

	// =====================================
	// KONVERSI JD
	// =====================================

	jdBase := mf.Floor(jdE2+0.5) - 0.5
	mx := jdBase + (t0+t)/24 - dt/86400

	var p1, p4, u1, u2, u3, u4 *float64

	if tm1 != nil {
		p1 = Ptr(jdBase + (t0+t-*tm1)/24 - dt/86400)
		p4 = Ptr(jdBase + (t0+t+*tm1)/24 - dt/86400)
	}

	if tm2 != nil {
		u1 = Ptr(jdBase + (t0+t-*tm2)/24 - dt/86400)
		u4 = Ptr(jdBase + (t0+t+*tm2)/24 - dt/86400)
	}

	if tm3 != nil {
		u2 = Ptr(jdBase + (t0+t-*tm3)/24 - dt/86400)
		u3 = Ptr(jdBase + (t0+t+*tm3)/24 - dt/86400)
	}

	// =====================================
	// DURASI
	// =====================================

	var durP, durU, durT *float64
	if tm1 != nil {
		durP = Ptr(2 * *tm1)
	}
	if tm2 != nil {
		durU = Ptr(2 * *tm2)
	}
	if tm3 != nil {
		durT = Ptr(2 * *tm3)
	}

	// =====================================
	// MAGNITUDE
	// =====================================

	magPen := (l1 - d) / (2 * sm)
	var magUmb *float64
	if hasUmbral {
		magUmb = Ptr((l2 - d) / (2 * sm))
	}

	radPen := l1 - sm
	var radUmb *float64
	if hasUmbral {
		radUmb = Ptr(l2 - sm)
	}

	return &lunarEclipseContacts{
		p1: p1, u1: u1, u2: u2, mx: mx, u3: u3, u4: u4, p4: p4,
		durP: durP, durU: durU, durT: durT,
		magPen: magPen, magUmb: magUmb, radPen: radPen, radUmb: radUmb,
		hasUmbral: hasUmbral, hasTotal: hasTotal,
	}
}

// LunarEclipseLocal: gerhana Bulan untuk lokasi pengamat (kontak, azimut & altitude Bulan toposentrik); nil bila
// tidak ada.
// CATATAN: tmZn tidak dipakai di Dart, dan Ada selalu true walaupun Bulan di bawah ufuk.
func (s *LunarEclipseService) LunarEclipseLocal(blnH, thnH int, gLon, gLat, elev, pres, temp, tmZn float64) *LunarEclipseLocalResult {
	bessel := s.LBesselian(blnH, thnH)
	if bessel == nil || !bessel.IsValid() {
		return nil
	}

	dt := bessel.DeltaT

	c := s.contacts(bessel)
	if c == nil {
		return nil
	}

	var jenis string
	if c.hasTotal {
		jenis = "GERHANA BULAN TOTAL"
	} else if c.hasUmbral {
		jenis = "GERHANA BULAN SEBAGIAN"
	} else {
		jenis = "GERHANA BULAN PENUMBRAL"
	}

	// Dart membuat instance lokal baru (menutupi field kelas).
	mo := &MoonFunction{}
	sn := &SunFunction{}

	// =====================================
	// AZIMUTH & ALTITUDE (pakai pres & temp)
	// =====================================

	azmP1 := s.az(mo, c.p1, dt, gLon, gLat, elev)
	azmU1 := s.az(mo, c.u1, dt, gLon, gLat, elev)
	azmU2 := s.az(mo, c.u2, dt, gLon, gLat, elev)
	azmMax := s.az(mo, &c.mx, dt, gLon, gLat, elev)
	azmU3 := s.az(mo, c.u3, dt, gLon, gLat, elev)
	azmU4 := s.az(mo, c.u4, dt, gLon, gLat, elev)
	azmP4 := s.az(mo, c.p4, dt, gLon, gLat, elev)

	altP1 := s.alt(mo, c.p1, dt, gLon, gLat, elev, pres, temp)
	altU1 := s.alt(mo, c.u1, dt, gLon, gLat, elev, pres, temp)
	altU2 := s.alt(mo, c.u2, dt, gLon, gLat, elev, pres, temp)
	altMax := s.alt(mo, &c.mx, dt, gLon, gLat, elev, pres, temp)
	altU3 := s.alt(mo, c.u3, dt, gLon, gLat, elev, pres, temp)
	altU4 := s.alt(mo, c.u4, dt, gLon, gLat, elev, pres, temp)
	altP4 := s.alt(mo, c.p4, dt, gLon, gLat, elev, pres, temp)

	// =====================================
	// DATA EPHEMERIS SAAT PUNCAK
	// =====================================

	sunData, moonData := s.ephemerisAtMax(c.mx, sn, mo)

	// =====================================
	// RETURN
	// =====================================

	return &LunarEclipseLocalResult{
		IsValid: true,
		Ada:     true,
		P1:      c.p1, U1: c.u1, U2: c.u2, Mx: Ptr(c.mx), U3: c.u3, U4: c.u4, P4: c.p4,
		AzmP1: azmP1, AzmU1: azmU1, AzmU2: azmU2, AzmMx: azmMax, AzmU3: azmU3, AzmU4: azmU4, AzmP4: azmP4,
		AltP1: altP1, AltU1: altU1, AltU2: altU2, AltMx: altMax, AltU3: altU3, AltU4: altU4, AltP4: altP4,
		DurasiPenumbral: c.durP, DurasiUmbral: c.durU, DurasiTotal: c.durT,
		MagnitudePenumbral: Ptr(c.magPen), MagnitudeUmbral: c.magUmb,
		RadiusPenumbral: Ptr(c.radPen), RadiusUmbral: c.radUmb,
		DeltaT:    Ptr(dt),
		Besselian: bessel,
		Sun:       sunData,
		Moon:      moonData,
		Jenis:     jenis,
	}
}

func (*LunarEclipseService) alt(mo *MoonFunction, jd *float64, dt, gLon, gLat, elev, pres, temp float64) *float64 {
	if jd == nil {
		return nil
	}
	return Ptr(mo.MoonTopocentricAltitude(*jd, dt, gLon, gLat, elev, pres, temp, "htoc"))
}

func (*LunarEclipseService) az(mo *MoonFunction, jd *float64, dt, gLon, gLat, elev float64) *float64 {
	if jd == nil {
		return nil
	}
	return Ptr(mo.MoonTopocentricAzimuth(*jd, dt, gLon, gLat, elev))
}

// LunarEclipseGlobal: gerhana Bulan global (geosentrik) untuk bulan Hijriah blnH/thnH; nil bila tidak ada.
func (s *LunarEclipseService) LunarEclipseGlobal(blnH, thnH int) *LunarEclipseGlobalResult {
	bessel := s.LBesselian(blnH, thnH)
	if bessel == nil || !bessel.IsValid() {
		return nil
	}

	c := s.contacts(bessel)
	if c == nil {
		return nil
	}

	var jenis string

	if c.hasTotal {
		jenis = "GERHANA BULAN TOTAL"
	} else if c.hasUmbral {
		jenis = "GERHANA BULAN SEBAGIAN"
	} else {
		jenis = "GERHANA BULAN PENUMBRAL"
	}

	// =====================================
	// DATA EPHEMERIS SAAT PUNCAK
	// =====================================

	sunData, moonData := s.ephemerisAtMax(c.mx, &s.Sn, &s.Mo)

	// =====================================
	// RETURN
	// =====================================

	return &LunarEclipseGlobalResult{
		IsValid: true,
		P1:      c.p1, U1: c.u1, U2: c.u2, Mx: Ptr(c.mx), U3: c.u3, U4: c.u4, P4: c.p4,
		DurasiPenumbral: c.durP, DurasiUmbral: c.durU, DurasiTotal: c.durT,
		MagnitudePenumbral: Ptr(c.magPen), MagnitudeUmbral: c.magUmb,
		RadiusPenumbral: Ptr(c.radPen), RadiusUmbral: c.radUmb,
		Besselian: bessel,
		Sun:       sunData,
		Moon:      moonData,
		Jenis:     jenis,
	}
}

// HISAB GERHANA BULAN GLOBAL PER RENTANG TAHUN

// LunarEclipseGlobalRangeHijri: daftar gerhana Bulan global untuk tahun Hijriah tahunAwalH..tahunAkhirH (inklusif).
func (s *LunarEclipseService) LunarEclipseGlobalRangeHijri(tahunAwalH, tahunAkhirH int) []LunarEclipseGlobalSummary {
	hasil := []LunarEclipseGlobalSummary{}

	for thn := tahunAwalH; thn <= tahunAkhirH; thn++ {
		for bln := 1; bln <= 12; bln++ {
			eclipse := s.LunarEclipseGlobal(bln, thn)

			if eclipse == nil || !eclipse.IsValid {
				continue
			}

			hasil = append(hasil, LunarEclipseGlobalSummary{
				TahunHijri:      thn,
				BulanHijri:      bln,
				P1:              eclipse.P1,
				U1:              eclipse.U1,
				U2:              eclipse.U2,
				Mx:              eclipse.Mx,
				U3:              eclipse.U3,
				U4:              eclipse.U4,
				P4:              eclipse.P4,
				DurasiPenumbral: eclipse.DurasiPenumbral,
				DurasiUmbral:    eclipse.DurasiUmbral,
				DurasiTotal:     eclipse.DurasiTotal,
				Besselian:       eclipse.Besselian,
				Sun:             eclipse.Sun,
				Moon:            eclipse.Moon,
				Jenis:           eclipse.Jenis,
			})
		}
	}

	return hasil
}

// GERHANA BULAN LOKAL PER RENTANG TAHUN

// LunarEclipseLocalRangeHijri: daftar gerhana Bulan lokal untuk tahun Hijriah tahunAwalH..tahunAkhirH (inklusif).
// Kontak dikonversi sesuai timeScale (nilai selain TimeScaleJdUT diperlakukan sebagai TimeScaleJdTD);
// azimut/altitude tidak ikut dikonversi.
func (s *LunarEclipseService) LunarEclipseLocalRangeHijri(tahunAwalH, tahunAkhirH int, gLon, gLat, elev, pres, temp, tmZn float64, timeScale TimeScale) []LunarEclipseLocalSummary {
	hasil := []LunarEclipseLocalSummary{}

	for thn := tahunAwalH; thn <= tahunAkhirH; thn++ {
		for bln := 1; bln <= 12; bln++ {
			eclipse := s.LunarEclipseLocal(bln, thn, gLon, gLat, elev, pres, temp, tmZn)

			if eclipse == nil || !eclipse.Ada {
				continue
			}

			// ============================
			// Tentukan JD sesuai TimeScale
			// ============================
			// CATATAN: nilai kontak dari LunarEclipseLocal sudah dikurangi ΔT (UT), tetapi Dart
			// menganggapnya TD sehingga jdUT mengurangi ΔT sekali lagi. Dipertahankan demi paritas.
			p1 := s.convert(eclipse.P1, eclipse, timeScale)
			u1 := s.convert(eclipse.U1, eclipse, timeScale)
			u2 := s.convert(eclipse.U2, eclipse, timeScale)
			mx := s.convert(eclipse.Mx, eclipse, timeScale)
			u3 := s.convert(eclipse.U3, eclipse, timeScale)
			u4 := s.convert(eclipse.U4, eclipse, timeScale)
			p4 := s.convert(eclipse.P4, eclipse, timeScale)

			hasil = append(hasil, LunarEclipseLocalSummary{
				TahunHijri: thn,
				BulanHijri: bln,
				// Kontak (JD) - sudah dikonversi TimeScale
				P1: p1, U1: u1, U2: u2, Mx: mx, U3: u3, U4: u4, P4: p4,
				// Altitude (nilai sebenarnya, TIDAK ikut TimeScale)
				AltP1: eclipse.AltP1, AltU1: eclipse.AltU1, AltU2: eclipse.AltU2, AltMx: eclipse.AltMx,
				AltU3: eclipse.AltU3, AltU4: eclipse.AltU4, AltP4: eclipse.AltP4,
				// Azimuth (nilai sebenarnya, TIDAK ikut TimeScale)
				AzmP1: eclipse.AzmP1, AzmU1: eclipse.AzmU1, AzmU2: eclipse.AzmU2, AzmMx: eclipse.AzmMx,
				AzmU3: eclipse.AzmU3, AzmU4: eclipse.AzmU4, AzmP4: eclipse.AzmP4,
				// Durasi
				DurasiPenumbral: eclipse.DurasiPenumbral, DurasiUmbral: eclipse.DurasiUmbral,
				DurasiTotal: eclipse.DurasiTotal,
				// Magnitudo
				MagnitudePenumbral: eclipse.MagnitudePenumbral, MagnitudeUmbral: eclipse.MagnitudeUmbral,
				// Radius
				RadiusPenumbral: eclipse.RadiusPenumbral, RadiusUmbral: eclipse.RadiusUmbral,
				// Delta T
				DeltaT: eclipse.DeltaT,
				// Elemen Besselian
				Besselian: eclipse.Besselian,
				// Ephemeris saat puncak
				SunData:  eclipse.Sun,
				MoonData: eclipse.Moon,
				// Jenis gerhana
				Jenis: eclipse.Jenis,
			})
		}
	}
	return hasil
}

func (*LunarEclipseService) convert(jd *float64, eclipse *LunarEclipseLocalResult, timeScale TimeScale) *float64 {
	if jd == nil {
		return nil
	}
	if timeScale == TimeScaleJdUT {
		dt := 0.0
		if eclipse.DeltaT != nil {
			dt = *eclipse.DeltaT
		}
		return Ptr(*jd - dt/86400.0)
	}
	return Ptr(*jd) // sudah TD
}

// safe: nil bila NaN atau tidak berhingga.
func (*LunarEclipseService) safe(v float64) *float64 {
	if math.IsNaN(v) || !isFinite(v) {
		return nil
	}
	return Ptr(v)
}

// ephemerisAtMax: bagian "DATA EPHEMERIS SAAT PUNCAK" yang identik di Dart lunarEclipseLocal &
// lunarEclipseGlobal. Mengembalikan data Matahari & Bulan (ra dalam jam).
func (s *LunarEclipseService) ephemerisAtMax(mx float64, sn *SunFunction, mo *MoonFunction) (sunData, moonData *EclipseEphemerisBody) {
	if isFinite(mx) {
		raS := s.safe(sn.SunGeocentricRightAscension(mx, 0))
		dcS := s.safe(sn.SunGeocentricDeclination(mx, 0))
		sdS := s.safe(sn.SunGeocentricSemidiameter(mx, 0))
		hpS := s.safe(sn.SunEquatorialHorizontalParallax(mx, 0))

		raM := s.safe(mo.MoonGeocentricRightAscension(mx, 0))
		dcM := s.safe(mo.MoonGeocentricDeclination(mx, 0))
		sdM := s.safe(mo.MoonGeocentricSemidiameter(mx, 0))
		hpM := s.safe(mo.MoonEquatorialHorizontalParallax(mx, 0))

		sunData = &EclipseEphemerisBody{
			Ra:  lunarEclipseRaHours(raS), // konversi ke jam
			Dec: dcS,
			Sd:  sdS,
			Hp:  hpS,
		}

		moonData = &EclipseEphemerisBody{
			Ra:  lunarEclipseRaHours(raM), // konversi ke jam
			Dec: dcM,
			Sd:  sdM,
			Hp:  hpM,
		}
	}

	return sunData, moonData
}

// lunarEclipseRaHours: ra (derajat) / 15 → jam; nil tetap nil.
func lunarEclipseRaHours(ra *float64) *float64 {
	if ra == nil {
		return nil
	}
	return Ptr(*ra / 15.0)
}
