package persistimes

import "math"

// solarEclipseGlobalContacts: port kelas dalam Java GlobalContacts: wadah variabel kontak P/U/C dan blok hisab
// tiap kontak dari SolarEclipseGlobal (di Java dipecah karena batas 64 KB bytecode per method). Isi tiap method =
// blok Dart/TS yang sama, baris per baris. Field pointer nil = belum dihitung (Double null di Java).
type solarEclipseGlobalContacts struct {
	se   *SolarEclipseService
	t0   float64
	dt   float64
	jde2 float64
	x    []float64
	y    []float64
	d    []float64
	mu   []float64
	l1   []float64
	l2   []float64
	e2   float64
	ba   float64
	ab   float64

	jdSolarEclipseP1TD *float64
	jdSolarEclipseP2TD *float64
	jdSolarEclipseP3TD *float64
	jdSolarEclipseP4TD *float64
	jdSolarEclipseP1UT *float64
	jdSolarEclipseP2UT *float64
	jdSolarEclipseP3UT *float64
	jdSolarEclipseP4UT *float64
	ldP1               *float64
	ldP2               *float64
	ldP3               *float64
	ldP4               *float64
	piP1               *float64
	piP2               *float64
	piP3               *float64
	piP4               *float64
	altP1              *float64
	altP2              *float64
	altP3              *float64
	altP4              *float64
	azmP1              *float64
	azmP2              *float64
	azmP3              *float64
	azmP4              *float64
	jdSolarEclipseU1TD *float64
	jdSolarEclipseU2TD *float64
	jdSolarEclipseU3TD *float64
	jdSolarEclipseU4TD *float64
	jdSolarEclipseU1UT *float64
	jdSolarEclipseU2UT *float64
	jdSolarEclipseU3UT *float64
	jdSolarEclipseU4UT *float64
	altU1              *float64
	altU2              *float64
	altU3              *float64
	altU4              *float64
	azmU1              *float64
	azmU2              *float64
	azmU3              *float64
	azmU4              *float64
	piU1               *float64
	piU2               *float64
	piU3               *float64
	piU4               *float64
	ldU1               *float64
	ldU2               *float64
	ldU3               *float64
	ldU4               *float64
	jdSolarEclipseC1TD *float64
	jdSolarEclipseC2TD *float64
	jdSolarEclipseC1UT *float64
	jdSolarEclipseC2UT *float64
	altC1              *float64
	altC2              *float64
	azmC1              *float64
	azmC2              *float64
	piC1               *float64
	piC2               *float64
	ldC1               *float64
	ldC2               *float64
}

func (g *solarEclipseGlobalContacts) contactP1P4() {
	//KONTAK P1 & P4
	//Penumbral First External Contact (P1)

	xP1 := 0.0
	yP1 := 0.0
	dP1 := 0.0
	muP1 := 0.0
	xpP1 := 0.0
	ypP1 := 0.0
	l1P1 := 0.0
	omP1 := 0.0
	msP1 := 0.0
	y1P1 := 0.0
	m1P1 := 0.0
	roP1 := 0.0
	n2P1 := 0.0
	nsP1 := 0.0
	psP1 := 0.0

	tuP1 := 0.0
	tP1 := 0.0

	tP1 += tuP1

	for i := 1; i <= 5; i++ {
		xP1 =
			g.x[0] +
				g.x[1]*tP1 +
				g.x[2]*tP1*tP1 +
				g.x[3]*tP1*tP1*tP1 +
				g.x[4]*tP1*tP1*tP1*tP1

		yP1 =
			g.y[0] +
				g.y[1]*tP1 +
				g.y[2]*tP1*tP1 +
				g.y[3]*tP1*tP1*tP1 +
				g.y[4]*tP1*tP1*tP1*tP1

		dP1 =
			g.d[0] +
				g.d[1]*tP1 +
				g.d[2]*tP1*tP1 +
				g.d[3]*tP1*tP1*tP1 +
				g.d[4]*tP1*tP1*tP1*tP1

		muP1 =
			g.mu[0] +
				g.mu[1]*tP1 +
				g.mu[2]*tP1*tP1 +
				g.mu[3]*tP1*tP1*tP1 +
				g.mu[4]*tP1*tP1*tP1*tP1

		xpP1 =
			g.x[1] +
				2*g.x[2]*tP1 +
				3*g.x[3]*tP1*tP1 +
				4*g.x[4]*tP1*tP1*tP1

		ypP1 =
			g.y[1] +
				2*g.y[2]*tP1 +
				3*g.y[3]*tP1*tP1 +
				4*g.y[4]*tP1*tP1*tP1

		l1P1 =
			g.l1[0] +
				g.l1[1]*tP1 +
				g.l1[2]*tP1*tP1 +
				g.l1[3]*tP1*tP1*tP1 +
				g.l1[4]*tP1*tP1*tP1*tP1

		omP1 = SafeMath.SafeDiv(
			1.0,
			SafeMath.Sqrt(1-g.e2*math.Cos(g.se.Mf.Rad(dP1))*math.Cos(g.se.Mf.Rad(dP1))), 0.0)

		msP1 = SafeMath.Sqrt(xP1*xP1 + yP1*yP1)

		y1P1 = yP1 * omP1
		m1P1 = SafeMath.Sqrt(xP1*xP1 + y1P1*y1P1)
		roP1 = SafeMath.SafeDiv(msP1, m1P1, 0.0)

		n2P1 = xpP1*xpP1 + ypP1*ypP1
		nsP1 = SafeMath.Sqrt(n2P1)

		psP1 = SafeMath.Asin(
			SafeMath.SafeDiv((xP1*ypP1 - xpP1*yP1), (nsP1 * (l1P1 + roP1)), 0.0))

		tuP1 =
			SafeMath.SafeDiv((l1P1+roP1), nsP1, 0.0)*-math.Cos(psP1) -
				SafeMath.SafeDiv((xP1*xpP1+yP1*ypP1), (nsP1*nsP1), 0.0)

		tP1 = tP1 + tuP1
	}

	p1TD := g.se.Mf.Mod(g.t0+tP1, 24.0)
	p1UT := g.se.Mf.Mod(p1TD-g.dt/3600.0, 24.0)

	// Koordinat saat kontak P1
	d1P1 := g.se.Mf.Deg(
		math.Atan(
			SafeMath.SafeDiv(math.Sin(g.se.Mf.Rad(dP1)), (math.Cos(g.se.Mf.Rad(dP1)) * g.ba), 0.0)))

	rhP1 := SafeMath.Sqrt(
		math.Sin(g.se.Mf.Rad(dP1))*math.Sin(g.se.Mf.Rad(dP1)) +
			(math.Cos(g.se.Mf.Rad(dP1))*g.ba)*(math.Cos(g.se.Mf.Rad(dP1))*g.ba))

	yIP1 := SafeMath.SafeDiv(yP1, rhP1, 0.0)
	mIP1 := SafeMath.Sqrt(xP1*xP1 + yIP1*yIP1)

	x1P1 := SafeMath.SafeDiv(xP1, mIP1, 0.0)
	y2P1 := SafeMath.SafeDiv(yIP1, mIP1, 0.0)

	pi1P1 := g.se.Mf.Deg(SafeMath.Asin(y2P1 * math.Cos(g.se.Mf.Rad(d1P1))))

	g.piP1 = Ptr(g.se.Mf.Deg(math.Atan(g.ab * math.Tan(g.se.Mf.Rad(pi1P1)))))

	x2P1 := -y2P1 * math.Sin(g.se.Mf.Rad(dP1))

	haP1 := g.se.Mf.Mod(g.se.Mf.Deg(math.Atan2(x1P1, x2P1)), 360.0)

	caP1 := haP1 - muP1 + (0.004178 * g.dt)

	// ldP1; // CATATAN: pernyataan tanpa efek di Dart/TS (bukan statement valid di Java).

	if caP1 > 180 {
		g.ldP1 = Ptr(caP1 - 360)
	} else if caP1 < -180 {
		g.ldP1 = Ptr(caP1 + 360)
	} else {
		g.ldP1 = Ptr(caP1)
	}

	// Azimuth dan Altitude
	g.altP1 = Ptr(g.se.Mf.Deg(SafeMath.Asin(math.Sin(g.se.Mf.Rad(*g.piP1))*math.Sin(g.se.Mf.Rad(dP1)) + math.Cos(g.se.Mf.Rad(*g.piP1))*math.Cos(g.se.Mf.Rad(dP1))*math.Cos(g.se.Mf.Rad(haP1)))))

	g.azmP1 = Ptr(g.se.Mf.Mod(g.se.Mf.Deg(math.Atan2(math.Sin(g.se.Mf.Rad(haP1)), math.Cos(g.se.Mf.Rad(haP1))*math.Sin(g.se.Mf.Rad(*g.piP1))-math.Tan(g.se.Mf.Rad(dP1))*math.Cos(g.se.Mf.Rad(*g.piP1))))+180, 360.0))

	//Waktu Kontak P1

	g.jdSolarEclipseP1TD = Ptr(g.se.Mf.Floor(g.jde2-0.5) + 0.5 + p1TD/24.0)
	g.jdSolarEclipseP1UT = Ptr(g.se.Mf.Floor(g.jde2-0.5) + 0.5 + p1UT/24.0)

	// Penumbral Last External Contact (P4)

	xP4 := 0.0
	yP4 := 0.0
	dP4 := 0.0
	muP4 := 0.0
	xpP4 := 0.0
	ypP4 := 0.0
	l1P4 := 0.0
	omP4 := 0.0
	msP4 := 0.0
	y1P4 := 0.0
	m1P4 := 0.0
	roP4 := 0.0
	n2P4 := 0.0
	nsP4 := 0.0
	psP4 := 0.0

	tuP4 := 0.0
	tP4 := 0.0

	tP4 += tuP4

	for i := 1; i <= 5; i++ {
		xP4 =
			g.x[0] +
				g.x[1]*tP4 +
				g.x[2]*tP4*tP4 +
				g.x[3]*tP4*tP4*tP4 +
				g.x[4]*tP4*tP4*tP4*tP4

		yP4 =
			g.y[0] +
				g.y[1]*tP4 +
				g.y[2]*tP4*tP4 +
				g.y[3]*tP4*tP4*tP4 +
				g.y[4]*tP4*tP4*tP4*tP4

		dP4 =
			g.d[0] +
				g.d[1]*tP4 +
				g.d[2]*tP4*tP4 +
				g.d[3]*tP4*tP4*tP4 +
				g.d[4]*tP4*tP4*tP4*tP4

		muP4 =
			g.mu[0] +
				g.mu[1]*tP4 +
				g.mu[2]*tP4*tP4 +
				g.mu[3]*tP4*tP4*tP4 +
				g.mu[4]*tP4*tP4*tP4*tP4

		xpP4 =
			g.x[1] +
				2*g.x[2]*tP4 +
				3*g.x[3]*tP4*tP4 +
				4*g.x[4]*tP4*tP4*tP4

		ypP4 =
			g.y[1] +
				2*g.y[2]*tP4 +
				3*g.y[3]*tP4*tP4 +
				4*g.y[4]*tP4*tP4*tP4

		l1P4 =
			g.l1[0] +
				g.l1[1]*tP4 +
				g.l1[2]*tP4*tP4 +
				g.l1[3]*tP4*tP4*tP4 +
				g.l1[4]*tP4*tP4*tP4*tP4

		omP4 = SafeMath.SafeDiv(
			1.0,
			SafeMath.Sqrt(
				1.0-g.e2*math.Cos(g.se.Mf.Rad(dP4))*math.Cos(g.se.Mf.Rad(dP4))), 0.0)

		msP4 = SafeMath.Sqrt(xP4*xP4 + yP4*yP4)

		y1P4 = yP4 * omP4

		m1P4 = SafeMath.Sqrt(xP4*xP4 + y1P4*y1P4)

		roP4 = SafeMath.SafeDiv(msP4, m1P4, 0.0)

		n2P4 = xpP4*xpP4 + ypP4*ypP4

		nsP4 = SafeMath.Sqrt(n2P4)

		psP4 = SafeMath.Asin(
			SafeMath.SafeDiv((xP4*ypP4 - xpP4*yP4), (nsP4 * (l1P4 + roP4)), 0.0))

		tuP4 =
			SafeMath.SafeDiv((l1P4+roP4), nsP4, 0.0)*math.Cos(psP4) -
				SafeMath.SafeDiv((xP4*xpP4+yP4*ypP4), (nsP4*nsP4), 0.0)

		tP4 = tP4 + tuP4
	}

	p4TD := g.se.Mf.Mod(g.t0+tP4, 24.0)
	p4UT := g.se.Mf.Mod(p4TD-g.dt/3600.0, 24.0)

	// Koordinat saat kontak P4

	d1P4 := g.se.Mf.Deg(
		math.Atan(
			SafeMath.SafeDiv(math.Sin(g.se.Mf.Rad(dP4)), (math.Cos(g.se.Mf.Rad(dP4)) * g.ba), 0.0)))

	rhP4 := SafeMath.Sqrt(
		math.Sin(g.se.Mf.Rad(dP4))*math.Sin(g.se.Mf.Rad(dP4)) +
			(math.Cos(g.se.Mf.Rad(dP4))*g.ba)*(math.Cos(g.se.Mf.Rad(dP4))*g.ba))

	yIP4 := SafeMath.SafeDiv(yP4, rhP4, 0.0)

	mIP4 := SafeMath.Sqrt(xP4*xP4 + yIP4*yIP4)

	x1P4 := SafeMath.SafeDiv(xP4, mIP4, 0.0)
	y2P4 := SafeMath.SafeDiv(yIP4, mIP4, 0.0)

	pi1P4 := g.se.Mf.Deg(SafeMath.Asin(y2P4 * math.Cos(g.se.Mf.Rad(d1P4))))

	g.piP4 = Ptr(g.se.Mf.Deg(math.Atan(g.ab * math.Tan(g.se.Mf.Rad(pi1P4)))))

	x2P4 := -y2P4 * math.Sin(g.se.Mf.Rad(dP4))

	haP4 := g.se.Mf.Mod(g.se.Mf.Deg(math.Atan2(x1P4, x2P4)), 360.0)

	caP4 := haP4 - muP4 + (0.004178 * g.dt)

	// ldP4; // CATATAN: pernyataan tanpa efek di Dart/TS (bukan statement valid di Java).

	if caP4 > 180.0 {
		g.ldP4 = Ptr(caP4 - 360.0)
	} else if caP4 < -180.0 {
		g.ldP4 = Ptr(caP4 + 360.0)
	} else {
		g.ldP4 = Ptr(caP4)
	}

	// Azimuth dan Altitude saat kontak P4

	g.altP4 = Ptr(g.se.Mf.Deg(SafeMath.Asin(math.Sin(g.se.Mf.Rad(*g.piP4))*math.Sin(g.se.Mf.Rad(dP4)) + math.Cos(g.se.Mf.Rad(*g.piP4))*math.Cos(g.se.Mf.Rad(dP4))*math.Cos(g.se.Mf.Rad(haP4)))))

	g.azmP4 = Ptr(g.se.Mf.Mod(g.se.Mf.Deg(math.Atan2(math.Sin(g.se.Mf.Rad(haP4)), math.Cos(g.se.Mf.Rad(haP4))*math.Sin(g.se.Mf.Rad(*g.piP4))-math.Tan(g.se.Mf.Rad(dP4))*math.Cos(g.se.Mf.Rad(*g.piP4))))+180.0, 360.0))

	//Waktu Kontak P4

	g.jdSolarEclipseP4TD = Ptr(g.se.Mf.Floor(g.jde2-0.5) + 0.5 + p4TD/24.0)
	g.jdSolarEclipseP4UT = Ptr(g.se.Mf.Floor(g.jde2-0.5) + 0.5 + p4UT/24.0)
}

func (g *solarEclipseGlobalContacts) contactP2P3() {
	//KONTAK P2 & P3
	// ===============================
	// Penumbral First Internal Contact (P2)
	// ===============================

	xP2 := 0.0
	yP2 := 0.0
	dP2 := 0.0
	muP2 := 0.0
	xpP2 := 0.0
	ypP2 := 0.0
	l1P2 := 0.0
	omP2 := 0.0
	msP2 := 0.0
	y1P2 := 0.0
	m1P2 := 0.0
	roP2 := 0.0
	n2P2 := 0.0
	nsP2 := 0.0
	psP2 := 0.0

	tuP2 := 0.0
	tP2 := 0.0

	tP2 += tuP2

	for i := 1; i <= 5; i++ {
		xP2 =
			g.x[0] +
				g.x[1]*tP2 +
				g.x[2]*tP2*tP2 +
				g.x[3]*tP2*tP2*tP2 +
				g.x[4]*tP2*tP2*tP2*tP2

		yP2 =
			g.y[0] +
				g.y[1]*tP2 +
				g.y[2]*tP2*tP2 +
				g.y[3]*tP2*tP2*tP2 +
				g.y[4]*tP2*tP2*tP2*tP2

		dP2 =
			g.d[0] +
				g.d[1]*tP2 +
				g.d[2]*tP2*tP2 +
				g.d[3]*tP2*tP2*tP2 +
				g.d[4]*tP2*tP2*tP2*tP2

		muP2 =
			g.mu[0] +
				g.mu[1]*tP2 +
				g.mu[2]*tP2*tP2 +
				g.mu[3]*tP2*tP2*tP2 +
				g.mu[4]*tP2*tP2*tP2*tP2

		xpP2 =
			g.x[1] +
				2*g.x[2]*tP2 +
				3*g.x[3]*tP2*tP2 +
				4*g.x[4]*tP2*tP2*tP2

		ypP2 =
			g.y[1] +
				2*g.y[2]*tP2 +
				3*g.y[3]*tP2*tP2 +
				4*g.y[4]*tP2*tP2*tP2

		l1P2 =
			g.l1[0] +
				g.l1[1]*tP2 +
				g.l1[2]*tP2*tP2 +
				g.l1[3]*tP2*tP2*tP2 +
				g.l1[4]*tP2*tP2*tP2*tP2

		omP2 = SafeMath.SafeDiv(
			1.0,
			SafeMath.Sqrt(
				1.0-g.e2*math.Cos(g.se.Mf.Rad(dP2))*math.Cos(g.se.Mf.Rad(dP2))), 0.0)

		msP2 = SafeMath.Sqrt(xP2*xP2 + yP2*yP2)

		y1P2 = yP2 * omP2

		m1P2 = SafeMath.Sqrt(xP2*xP2 + y1P2*y1P2)

		roP2 = SafeMath.SafeDiv(msP2, m1P2, 0.0)

		n2P2 = xpP2*xpP2 + ypP2*ypP2

		nsP2 = SafeMath.Sqrt(n2P2)

		psP2 = SafeMath.Asin(
			SafeMath.SafeDiv((xP2*ypP2 - xpP2*yP2), (nsP2 * (l1P2 - roP2)), 0.0))

		tuP2 =
			(SafeMath.SafeDiv((roP2-l1P2), nsP2, 0.0))*-math.Cos(psP2) -
				SafeMath.SafeDiv((xP2*xpP2+yP2*ypP2), (nsP2*nsP2), 0.0)

		tP2 = tP2 + tuP2
	}

	p2TD := g.se.Mf.Mod(g.t0+tP2, 24.0)

	p2UT := g.se.Mf.Mod(p2TD-g.dt/3600.0, 24.0)

	// Koordinat saat kontak P2

	d1P2 := g.se.Mf.Deg(
		math.Atan(
			SafeMath.SafeDiv(math.Sin(g.se.Mf.Rad(dP2)), (math.Cos(g.se.Mf.Rad(dP2)) * g.ba), 0.0)))

	rhP2 := SafeMath.Sqrt(
		math.Sin(g.se.Mf.Rad(dP2))*math.Sin(g.se.Mf.Rad(dP2)) +
			(math.Cos(g.se.Mf.Rad(dP2))*g.ba)*(math.Cos(g.se.Mf.Rad(dP2))*g.ba))

	yIP2 := SafeMath.SafeDiv(yP2, rhP2, 0.0)

	mIP2 := SafeMath.Sqrt(xP2*xP2 + yIP2*yIP2)

	x1P2 := SafeMath.SafeDiv(xP2, mIP2, 0.0)

	y2P2 := SafeMath.SafeDiv(yIP2, mIP2, 0.0)

	pi1P2 := g.se.Mf.Deg(SafeMath.Asin(y2P2 * math.Cos(g.se.Mf.Rad(d1P2))))

	g.piP2 = Ptr(g.se.Mf.Deg(math.Atan(g.ab * math.Tan(g.se.Mf.Rad(pi1P2)))))

	x2P2 := -y2P2 * math.Sin(g.se.Mf.Rad(dP2))

	haP2 := g.se.Mf.Mod(g.se.Mf.Deg(math.Atan2(x1P2, x2P2)), 360.0)

	caP2 := haP2 - muP2 + (0.004178 * g.dt)

	if caP2 > 180.0 {
		g.ldP2 = Ptr(caP2 - 360.0)
	} else if caP2 < -180.0 {
		g.ldP2 = Ptr(caP2 + 360.0)
	} else {
		g.ldP2 = Ptr(caP2)
	}

	// Azimuth dan Altitude saat kontak P2

	g.altP2 = Ptr(g.se.Mf.Deg(SafeMath.Asin(math.Sin(g.se.Mf.Rad(*g.piP2))*math.Sin(g.se.Mf.Rad(dP2)) + math.Cos(g.se.Mf.Rad(*g.piP2))*math.Cos(g.se.Mf.Rad(dP2))*math.Cos(g.se.Mf.Rad(haP2)))))

	g.azmP2 = Ptr(g.se.Mf.Mod(g.se.Mf.Deg(math.Atan2(math.Sin(g.se.Mf.Rad(haP2)), math.Cos(g.se.Mf.Rad(haP2))*math.Sin(g.se.Mf.Rad(*g.piP2))-math.Tan(g.se.Mf.Rad(dP2))*math.Cos(g.se.Mf.Rad(*g.piP2))))+180.0, 360.0))

	//Waktu Kontak P2

	g.jdSolarEclipseP2TD = Ptr(g.se.Mf.Floor(g.jde2-0.5) + 0.5 + p2TD/24.0)

	g.jdSolarEclipseP2UT = Ptr(g.se.Mf.Floor(g.jde2-0.5) + 0.5 + p2UT/24.0)

	// ===============================
	// Penumbral Last Internal Contact (P3)
	// ===============================

	xP3 := 0.0
	yP3 := 0.0
	dP3 := 0.0
	muP3 := 0.0
	xpP3 := 0.0
	ypP3 := 0.0
	l1P3 := 0.0
	omP3 := 0.0
	msP3 := 0.0
	y1P3 := 0.0
	m1P3 := 0.0
	roP3 := 0.0
	n2P3 := 0.0
	nsP3 := 0.0
	psP3 := 0.0

	tuP3 := 0.0
	tP3 := 0.0

	tP3 += tuP3

	for i := 1; i <= 5; i++ {
		xP3 =
			g.x[0] +
				g.x[1]*tP3 +
				g.x[2]*tP3*tP3 +
				g.x[3]*tP3*tP3*tP3 +
				g.x[4]*tP3*tP3*tP3*tP3

		yP3 =
			g.y[0] +
				g.y[1]*tP3 +
				g.y[2]*tP3*tP3 +
				g.y[3]*tP3*tP3*tP3 +
				g.y[4]*tP3*tP3*tP3*tP3

		dP3 =
			g.d[0] +
				g.d[1]*tP3 +
				g.d[2]*tP3*tP3 +
				g.d[3]*tP3*tP3*tP3 +
				g.d[4]*tP3*tP3*tP3*tP3

		muP3 =
			g.mu[0] +
				g.mu[1]*tP3 +
				g.mu[2]*tP3*tP3 +
				g.mu[3]*tP3*tP3*tP3 +
				g.mu[4]*tP3*tP3*tP3*tP3

		xpP3 =
			g.x[1] +
				2*g.x[2]*tP3 +
				3*g.x[3]*tP3*tP3 +
				4*g.x[4]*tP3*tP3*tP3

		ypP3 =
			g.y[1] +
				2*g.y[2]*tP3 +
				3*g.y[3]*tP3*tP3 +
				4*g.y[4]*tP3*tP3*tP3

		l1P3 =
			g.l1[0] +
				g.l1[1]*tP3 +
				g.l1[2]*tP3*tP3 +
				g.l1[3]*tP3*tP3*tP3 +
				g.l1[4]*tP3*tP3*tP3*tP3

		omP3 = SafeMath.SafeDiv(
			1.0,
			SafeMath.Sqrt(1-g.e2*math.Cos(g.se.Mf.Rad(dP3))*math.Cos(g.se.Mf.Rad(dP3))), 0.0)

		msP3 = SafeMath.Sqrt(xP3*xP3 + yP3*yP3)

		y1P3 = yP3 * omP3
		m1P3 = SafeMath.Sqrt(xP3*xP3 + y1P3*y1P3)

		roP3 = SafeMath.SafeDiv(msP3, m1P3, 0.0)

		n2P3 = xpP3*xpP3 + ypP3*ypP3
		nsP3 = SafeMath.Sqrt(n2P3)

		psP3 = SafeMath.Asin(
			SafeMath.SafeDiv((xP3*ypP3 - xpP3*yP3), (nsP3 * (l1P3 - roP3)), 0.0))

		tuP3 =
			SafeMath.SafeDiv((roP3-l1P3), nsP3, 0.0)*math.Cos(psP3) -
				SafeMath.SafeDiv((xP3*xpP3+yP3*ypP3), (nsP3*nsP3), 0.0)

		tP3 = tP3 + tuP3
	}

	// ===============================
	// Waktu P3
	// ===============================

	p3TD := g.se.Mf.Mod(g.t0+tP3, 24.0)
	p3UT := g.se.Mf.Mod(p3TD-g.dt/3600.0, 24.0)

	// ===============================
	// Koordinat saat kontak P3
	// ===============================

	d1P3 := g.se.Mf.Deg(
		math.Atan(
			SafeMath.SafeDiv(math.Sin(g.se.Mf.Rad(dP3)), (math.Cos(g.se.Mf.Rad(dP3)) * g.ba), 0.0)))

	rhP3 := SafeMath.Sqrt(
		math.Sin(g.se.Mf.Rad(dP3))*math.Sin(g.se.Mf.Rad(dP3)) +
			(math.Cos(g.se.Mf.Rad(dP3))*g.ba)*(math.Cos(g.se.Mf.Rad(dP3))*g.ba))

	yIP3 := SafeMath.SafeDiv(yP3, rhP3, 0.0)

	mIP3 := SafeMath.Sqrt(xP3*xP3 + yIP3*yIP3)

	x1P3 := SafeMath.SafeDiv(xP3, mIP3, 0.0)
	y2P3 := SafeMath.SafeDiv(yIP3, mIP3, 0.0)

	pi1P3 := g.se.Mf.Deg(SafeMath.Asin(y2P3 * math.Cos(g.se.Mf.Rad(d1P3))))

	g.piP3 = Ptr(g.se.Mf.Deg(math.Atan(g.ab * math.Tan(g.se.Mf.Rad(pi1P3)))))

	x2P3 := -y2P3 * math.Sin(g.se.Mf.Rad(dP3))

	haP3 := g.se.Mf.Mod(g.se.Mf.Deg(math.Atan2(x1P3, x2P3)), 360.0)

	caP3 := haP3 - muP3 + (0.004178 * g.dt)

	if caP3 > 180 {
		g.ldP3 = Ptr(caP3 - 360)
	} else if caP3 < -180 {
		g.ldP3 = Ptr(caP3 + 360)
	} else {
		g.ldP3 = Ptr(caP3)
	}

	// ===============================
	// Azimuth & Altitude P3
	// ===============================

	g.altP3 = Ptr(g.se.Mf.Deg(SafeMath.Asin(math.Sin(g.se.Mf.Rad(*g.piP3))*math.Sin(g.se.Mf.Rad(dP3)) + math.Cos(g.se.Mf.Rad(*g.piP3))*math.Cos(g.se.Mf.Rad(dP3))*math.Cos(g.se.Mf.Rad(haP3)))))

	g.azmP3 = Ptr(g.se.Mf.Mod(g.se.Mf.Deg(math.Atan2(math.Sin(g.se.Mf.Rad(haP3)), math.Cos(g.se.Mf.Rad(haP3))*math.Sin(g.se.Mf.Rad(*g.piP3))-math.Tan(g.se.Mf.Rad(dP3))*math.Cos(g.se.Mf.Rad(*g.piP3))))+180, 360.0))

	//Waktu Kontak P3

	g.jdSolarEclipseP3TD = Ptr(g.se.Mf.Floor(g.jde2-0.5) + 0.5 + p3TD/24.0)

	g.jdSolarEclipseP3UT = Ptr(g.se.Mf.Floor(g.jde2-0.5) + 0.5 + p3UT/24.0)
}

func (g *solarEclipseGlobalContacts) contactU1() {
	//KONTAK U1, U2, U3, U4

	// ===============================
	// U1
	// ===============================

	xU1 := 0.0
	yU1 := 0.0
	dU1 := 0.0
	muU1 := 0.0
	xpU1 := 0.0
	ypU1 := 0.0
	l2U1 := 0.0
	omU1 := 0.0
	msU1 := 0.0
	y1U1 := 0.0
	m1U1 := 0.0
	roU1 := 0.0
	n2U1 := 0.0
	nsU1 := 0.0
	psU1 := 0.0

	tuU1 := 0.0
	tU1 := 0.0

	tU1 += tuU1

	for i := 1; i <= 5; i++ {
		xU1 =
			g.x[0] +
				g.x[1]*tU1 +
				g.x[2]*tU1*tU1 +
				g.x[3]*tU1*tU1*tU1 +
				g.x[4]*tU1*tU1*tU1*tU1
		yU1 =
			g.y[0] +
				g.y[1]*tU1 +
				g.y[2]*tU1*tU1 +
				g.y[3]*tU1*tU1*tU1 +
				g.y[4]*tU1*tU1*tU1*tU1
		dU1 =
			g.d[0] +
				g.d[1]*tU1 +
				g.d[2]*tU1*tU1 +
				g.d[3]*tU1*tU1*tU1 +
				g.d[4]*tU1*tU1*tU1*tU1
		muU1 =
			g.mu[0] +
				g.mu[1]*tU1 +
				g.mu[2]*tU1*tU1 +
				g.mu[3]*tU1*tU1*tU1 +
				g.mu[4]*tU1*tU1*tU1*tU1

		xpU1 =
			g.x[1] +
				2*g.x[2]*tU1 +
				3*g.x[3]*tU1*tU1 +
				4*g.x[4]*tU1*tU1*tU1

		ypU1 =
			g.y[1] +
				2*g.y[2]*tU1 +
				3*g.y[3]*tU1*tU1 +
				4*g.y[4]*tU1*tU1*tU1

		l2U1 =
			g.l2[0] +
				g.l2[1]*tU1 +
				g.l2[2]*tU1*tU1 +
				g.l2[3]*tU1*tU1*tU1 +
				g.l2[4]*tU1*tU1*tU1*tU1

		omU1 = SafeMath.SafeDiv(
			1.0,
			SafeMath.Sqrt(1-g.e2*math.Cos(g.se.Mf.Rad(dU1))*math.Cos(g.se.Mf.Rad(dU1))), 0.0)
		msU1 = SafeMath.Sqrt(xU1*xU1 + yU1*yU1)

		y1U1 = yU1 * omU1
		m1U1 = SafeMath.Sqrt(xU1*xU1 + y1U1*y1U1)
		roU1 = SafeMath.SafeDiv(msU1, m1U1, 0.0)

		n2U1 = xpU1*xpU1 + ypU1*ypU1
		nsU1 = SafeMath.Sqrt(n2U1)

		if l2U1 < 0.0 {
			psU1 = SafeMath.Asin(
				SafeMath.SafeDiv((xU1*ypU1 - xpU1*yU1), (nsU1 * (l2U1 - roU1)), 0.0))
			tuU1 =
				SafeMath.SafeDiv((roU1-l2U1), nsU1, 0.0)*-math.Cos(psU1) -
					SafeMath.SafeDiv((xU1*xpU1+yU1*ypU1), (nsU1*nsU1), 0.0)
		} else {
			psU1 = SafeMath.Asin(
				SafeMath.SafeDiv((xU1*ypU1 - xpU1*yU1), (nsU1 * (l2U1 + roU1)), 0.0))
			tuU1 =
				SafeMath.SafeDiv((roU1+l2U1), nsU1, 0.0)*-math.Cos(psU1) -
					SafeMath.SafeDiv((xU1*xpU1+yU1*ypU1), (nsU1*nsU1), 0.0)
		}

		tU1 = tU1 + tuU1
	}

	// ===============================
	// Waktu U1
	// ===============================

	u1TD := g.se.Mf.Mod(g.t0+tU1, 24.0)
	u1UT := g.se.Mf.Mod(u1TD-g.dt/3600.0, 24.0)

	// ===============================
	// Koordinat saat kontak U1
	// ===============================

	d1U1 := g.se.Mf.Deg(
		math.Atan(
			SafeMath.SafeDiv(math.Sin(g.se.Mf.Rad(dU1)), (math.Cos(g.se.Mf.Rad(dU1)) * g.ba), 0.0)))

	rhU1 := SafeMath.Sqrt(
		math.Sin(g.se.Mf.Rad(dU1))*math.Sin(g.se.Mf.Rad(dU1)) +
			(math.Cos(g.se.Mf.Rad(dU1))*g.ba)*(math.Cos(g.se.Mf.Rad(dU1))*g.ba))

	yIU1 := SafeMath.SafeDiv(yU1, rhU1, 0.0)
	mIU1 := SafeMath.Sqrt(xU1*xU1 + yIU1*yIU1)

	x1U1 := SafeMath.SafeDiv(xU1, mIU1, 0.0)
	y2U1 := SafeMath.SafeDiv(yIU1, mIU1, 0.0)

	pi1U1 := g.se.Mf.Deg(SafeMath.Asin(y2U1 * math.Cos(g.se.Mf.Rad(d1U1))))

	g.piU1 = Ptr(g.se.Mf.Deg(math.Atan(g.ab * math.Tan(g.se.Mf.Rad(pi1U1)))))

	x2U1 := -y2U1 * math.Sin(g.se.Mf.Rad(dU1))

	haU1 := g.se.Mf.Mod(g.se.Mf.Deg(math.Atan2(x1U1, x2U1)), 360.0)

	caU1 := haU1 - muU1 + (0.004178 * g.dt)

	if caU1 > 180 {
		g.ldU1 = Ptr(caU1 - 360)
	} else if caU1 < -180 {
		g.ldU1 = Ptr(caU1 + 360)
	} else {
		g.ldU1 = Ptr(caU1)
	}

	// ===============================
	// Azimuth & Altitude U1
	// ===============================

	g.altU1 = Ptr(g.se.Mf.Deg(SafeMath.Asin(math.Sin(g.se.Mf.Rad(*g.piU1))*math.Sin(g.se.Mf.Rad(dU1)) + math.Cos(g.se.Mf.Rad(*g.piU1))*math.Cos(g.se.Mf.Rad(dU1))*math.Cos(g.se.Mf.Rad(haU1)))))

	g.azmU1 = Ptr(g.se.Mf.Mod(g.se.Mf.Deg(math.Atan2(math.Sin(g.se.Mf.Rad(haU1)), math.Cos(g.se.Mf.Rad(haU1))*math.Sin(g.se.Mf.Rad(*g.piU1))-math.Tan(g.se.Mf.Rad(dU1))*math.Cos(g.se.Mf.Rad(*g.piU1))))+180, 360.0))

	//Waktu Kontak U1

	g.jdSolarEclipseU1TD = Ptr(g.se.Mf.Floor(g.jde2-0.5) + 0.5 + u1TD/24.0)

	g.jdSolarEclipseU1UT = Ptr(g.se.Mf.Floor(g.jde2-0.5) + 0.5 + u1UT/24.0)
}

func (g *solarEclipseGlobalContacts) contactU2() {
	// ===============================
	// U2
	// ===============================

	xU2 := 0.0
	yU2 := 0.0
	dU2 := 0.0
	muU2 := 0.0
	xpU2 := 0.0
	ypU2 := 0.0
	l2U2 := 0.0
	omU2 := 0.0
	msU2 := 0.0
	y1U2 := 0.0
	m1U2 := 0.0
	roU2 := 0.0
	n2U2 := 0.0
	nsU2 := 0.0
	psU2 := 0.0

	tuU2 := 0.0
	tU2 := 0.0

	tU2 += tuU2

	for i := 1; i <= 5; i++ {
		xU2 =
			g.x[0] +
				g.x[1]*tU2 +
				g.x[2]*tU2*tU2 +
				g.x[3]*tU2*tU2*tU2 +
				g.x[4]*tU2*tU2*tU2*tU2

		yU2 =
			g.y[0] +
				g.y[1]*tU2 +
				g.y[2]*tU2*tU2 +
				g.y[3]*tU2*tU2*tU2 +
				g.y[4]*tU2*tU2*tU2*tU2

		dU2 =
			g.d[0] +
				g.d[1]*tU2 +
				g.d[2]*tU2*tU2 +
				g.d[3]*tU2*tU2*tU2 +
				g.d[4]*tU2*tU2*tU2*tU2

		muU2 =
			g.mu[0] +
				g.mu[1]*tU2 +
				g.mu[2]*tU2*tU2 +
				g.mu[3]*tU2*tU2*tU2 +
				g.mu[4]*tU2*tU2*tU2*tU2

		xpU2 =
			g.x[1] +
				2*g.x[2]*tU2 +
				3*g.x[3]*tU2*tU2 +
				4*g.x[4]*tU2*tU2*tU2

		ypU2 =
			g.y[1] +
				2*g.y[2]*tU2 +
				3*g.y[3]*tU2*tU2 +
				4*g.y[4]*tU2*tU2*tU2

		l2U2 =
			g.l2[0] +
				g.l2[1]*tU2 +
				g.l2[2]*tU2*tU2 +
				g.l2[3]*tU2*tU2*tU2 +
				g.l2[4]*tU2*tU2*tU2*tU2

		omU2 = SafeMath.SafeDiv(
			1.0,
			SafeMath.Sqrt(1-g.e2*math.Cos(g.se.Mf.Rad(dU2))*math.Cos(g.se.Mf.Rad(dU2))), 0.0)

		msU2 = SafeMath.Sqrt(xU2*xU2 + yU2*yU2)

		y1U2 = yU2 * omU2
		m1U2 = SafeMath.Sqrt(xU2*xU2 + y1U2*y1U2)
		roU2 = SafeMath.SafeDiv(msU2, m1U2, 0.0)

		n2U2 = xpU2*xpU2 + ypU2*ypU2
		nsU2 = SafeMath.Sqrt(n2U2)

		if l2U2 < 0.0 {
			psU2 = SafeMath.Asin(
				SafeMath.SafeDiv((xU2*ypU2 - xpU2*yU2), (nsU2 * (l2U2 + roU2)), 0.0))
		} else {
			psU2 = SafeMath.Asin(
				SafeMath.SafeDiv((xU2*ypU2 - xpU2*yU2), (nsU2 * (l2U2 - roU2)), 0.0))
		}

		if l2U2 < 0.0 {
			tuU2 =
				SafeMath.SafeDiv((roU2+l2U2), nsU2, 0.0)*-math.Cos(psU2) -
					SafeMath.SafeDiv((xU2*xpU2+yU2*ypU2), (nsU2*nsU2), 0.0)
		} else {
			tuU2 =
				SafeMath.SafeDiv((roU2-l2U2), nsU2, 0.0)*-math.Cos(psU2) -
					SafeMath.SafeDiv((xU2*xpU2+yU2*ypU2), (nsU2*nsU2), 0.0)
		}

		tU2 = tU2 + tuU2
	}

	u2TD := g.se.Mf.Mod(g.t0+tU2, 24.0)
	u2UT := g.se.Mf.Mod(u2TD-g.dt/3600.0, 24.0)

	// Koordinat saat kontak U2

	d1U2 := g.se.Mf.Deg(
		math.Atan(
			SafeMath.SafeDiv(math.Sin(g.se.Mf.Rad(dU2)), (math.Cos(g.se.Mf.Rad(dU2)) * g.ba), 0.0)))

	rhU2 := SafeMath.Sqrt(
		math.Sin(g.se.Mf.Rad(dU2))*math.Sin(g.se.Mf.Rad(dU2)) +
			(math.Cos(g.se.Mf.Rad(dU2))*g.ba)*(math.Cos(g.se.Mf.Rad(dU2))*g.ba))

	yIU2 := SafeMath.SafeDiv(yU2, rhU2, 0.0)
	mIU2 := SafeMath.Sqrt(xU2*xU2 + yIU2*yIU2)

	x1U2 := SafeMath.SafeDiv(xU2, mIU2, 0.0)
	y2U2 := SafeMath.SafeDiv(yIU2, mIU2, 0.0)

	pi1U2 := g.se.Mf.Deg(SafeMath.Asin(y2U2 * math.Cos(g.se.Mf.Rad(d1U2))))

	g.piU2 = Ptr(g.se.Mf.Deg(math.Atan(g.ab * math.Tan(g.se.Mf.Rad(pi1U2)))))

	x2U2 := -y2U2 * math.Sin(g.se.Mf.Rad(dU2))

	haU2 := g.se.Mf.Mod(g.se.Mf.Deg(math.Atan2(x1U2, x2U2)), 360.0)

	caU2 := haU2 - muU2 + (0.004178 * g.dt)

	if caU2 > 180 {
		g.ldU2 = Ptr(caU2 - 360)
	} else if caU2 < -180 {
		g.ldU2 = Ptr(caU2 + 360)
	} else {
		g.ldU2 = Ptr(caU2)
	}

	// Azimuth dan Altitude saat kontak U2

	g.altU2 = Ptr(g.se.Mf.Deg(SafeMath.Asin(math.Sin(g.se.Mf.Rad(*g.piU2))*math.Sin(g.se.Mf.Rad(dU2)) + math.Cos(g.se.Mf.Rad(*g.piU2))*math.Cos(g.se.Mf.Rad(dU2))*math.Cos(g.se.Mf.Rad(haU2)))))

	g.azmU2 = Ptr(g.se.Mf.Mod(g.se.Mf.Deg(math.Atan2(math.Sin(g.se.Mf.Rad(haU2)), math.Cos(g.se.Mf.Rad(haU2))*math.Sin(g.se.Mf.Rad(*g.piU2))-math.Tan(g.se.Mf.Rad(dU2))*math.Cos(g.se.Mf.Rad(*g.piU2))))+180, 360.0))

	//Waktu Kontak U2

	g.jdSolarEclipseU2TD = Ptr(g.se.Mf.Floor(g.jde2-0.5) + 0.5 + u2TD/24.0)

	g.jdSolarEclipseU2UT = Ptr(g.se.Mf.Floor(g.jde2-0.5) + 0.5 + u2UT/24.0)
}

func (g *solarEclipseGlobalContacts) contactU3() {
	// ===============================
	// U3
	// ===============================

	xU3 := 0.0
	yU3 := 0.0
	dU3 := 0.0
	muU3 := 0.0
	xpU3 := 0.0
	ypU3 := 0.0
	l2U3 := 0.0
	omU3 := 0.0
	msU3 := 0.0
	y1U3 := 0.0
	m1U3 := 0.0
	roU3 := 0.0
	n2U3 := 0.0
	nsU3 := 0.0
	psU3 := 0.0

	tuU3 := 0.0
	tU3 := 0.0

	tU3 += tuU3

	for i := 1; i <= 5; i++ {
		xU3 =
			g.x[0] +
				g.x[1]*tU3 +
				g.x[2]*tU3*tU3 +
				g.x[3]*tU3*tU3*tU3 +
				g.x[4]*tU3*tU3*tU3*tU3

		yU3 =
			g.y[0] +
				g.y[1]*tU3 +
				g.y[2]*tU3*tU3 +
				g.y[3]*tU3*tU3*tU3 +
				g.y[4]*tU3*tU3*tU3*tU3

		dU3 =
			g.d[0] +
				g.d[1]*tU3 +
				g.d[2]*tU3*tU3 +
				g.d[3]*tU3*tU3*tU3 +
				g.d[4]*tU3*tU3*tU3*tU3

		muU3 =
			g.mu[0] +
				g.mu[1]*tU3 +
				g.mu[2]*tU3*tU3 +
				g.mu[3]*tU3*tU3*tU3 +
				g.mu[4]*tU3*tU3*tU3*tU3

		xpU3 =
			g.x[1] +
				2*g.x[2]*tU3 +
				3*g.x[3]*tU3*tU3 +
				4*g.x[4]*tU3*tU3*tU3

		ypU3 =
			g.y[1] +
				2*g.y[2]*tU3 +
				3*g.y[3]*tU3*tU3 +
				4*g.y[4]*tU3*tU3*tU3

		l2U3 =
			g.l2[0] +
				g.l2[1]*tU3 +
				g.l2[2]*tU3*tU3 +
				g.l2[3]*tU3*tU3*tU3 +
				g.l2[4]*tU3*tU3*tU3*tU3

		omU3 = SafeMath.SafeDiv(
			1.0,
			SafeMath.Sqrt(1-g.e2*math.Cos(g.se.Mf.Rad(dU3))*math.Cos(g.se.Mf.Rad(dU3))), 0.0)

		msU3 = SafeMath.Sqrt(xU3*xU3 + yU3*yU3)

		y1U3 = yU3 * omU3
		m1U3 = SafeMath.Sqrt(xU3*xU3 + y1U3*y1U3)
		roU3 = SafeMath.SafeDiv(msU3, m1U3, 0.0)

		n2U3 = xpU3*xpU3 + ypU3*ypU3
		nsU3 = SafeMath.Sqrt(n2U3)

		if l2U3 < 0.0 {
			psU3 = SafeMath.Asin(
				SafeMath.SafeDiv((xU3*ypU3 - xpU3*yU3), (nsU3 * (l2U3 + roU3)), 0.0))
		} else {
			psU3 = SafeMath.Asin(
				SafeMath.SafeDiv((xU3*ypU3 - xpU3*yU3), (nsU3 * (l2U3 - roU3)), 0.0))
		}

		if l2U3 < 0.0 {
			tuU3 =
				SafeMath.SafeDiv((roU3+l2U3), nsU3, 0.0)*math.Cos(psU3) -
					SafeMath.SafeDiv((xU3*xpU3+yU3*ypU3), (nsU3*nsU3), 0.0)
		} else {
			tuU3 =
				SafeMath.SafeDiv((roU3-l2U3), nsU3, 0.0)*math.Cos(psU3) -
					SafeMath.SafeDiv((xU3*xpU3+yU3*ypU3), (nsU3*nsU3), 0.0)
		}

		tU3 = tU3 + tuU3
	}

	u3TD := g.se.Mf.Mod(g.t0+tU3, 24.0)
	u3UT := g.se.Mf.Mod(u3TD-g.dt/3600.0, 24.0)

	// Koordinat saat kontak U3

	d1U3 := g.se.Mf.Deg(
		math.Atan(
			SafeMath.SafeDiv(math.Sin(g.se.Mf.Rad(dU3)), (math.Cos(g.se.Mf.Rad(dU3)) * g.ba), 0.0)))

	rhU3 := SafeMath.Sqrt(
		math.Sin(g.se.Mf.Rad(dU3))*math.Sin(g.se.Mf.Rad(dU3)) +
			(math.Cos(g.se.Mf.Rad(dU3))*g.ba)*(math.Cos(g.se.Mf.Rad(dU3))*g.ba))

	yIU3 := SafeMath.SafeDiv(yU3, rhU3, 0.0)
	mIU3 := SafeMath.Sqrt(xU3*xU3 + yIU3*yIU3)

	x1U3 := SafeMath.SafeDiv(xU3, mIU3, 0.0)
	y2U3 := SafeMath.SafeDiv(yIU3, mIU3, 0.0)

	pi1U3 := g.se.Mf.Deg(SafeMath.Asin(y2U3 * math.Cos(g.se.Mf.Rad(d1U3))))

	g.piU3 = Ptr(g.se.Mf.Deg(math.Atan(g.ab * math.Tan(g.se.Mf.Rad(pi1U3)))))

	x2U3 := -y2U3 * math.Sin(g.se.Mf.Rad(dU3))

	haU3 := g.se.Mf.Mod(g.se.Mf.Deg(math.Atan2(x1U3, x2U3)), 360.0)

	caU3 := haU3 - muU3 + (0.004178 * g.dt)

	if caU3 > 180 {
		g.ldU3 = Ptr(caU3 - 360)
	} else if caU3 < -180 {
		g.ldU3 = Ptr(caU3 + 360)
	} else {
		g.ldU3 = Ptr(caU3)
	}

	// Azimuth dan Altitude saat kontak U3

	g.altU3 = Ptr(g.se.Mf.Deg(SafeMath.Asin(math.Sin(g.se.Mf.Rad(*g.piU3))*math.Sin(g.se.Mf.Rad(dU3)) + math.Cos(g.se.Mf.Rad(*g.piU3))*math.Cos(g.se.Mf.Rad(dU3))*math.Cos(g.se.Mf.Rad(haU3)))))

	g.azmU3 = Ptr(g.se.Mf.Mod(g.se.Mf.Deg(math.Atan2(math.Sin(g.se.Mf.Rad(haU3)), math.Cos(g.se.Mf.Rad(haU3))*math.Sin(g.se.Mf.Rad(*g.piU3))-math.Tan(g.se.Mf.Rad(dU3))*math.Cos(g.se.Mf.Rad(*g.piU3))))+180, 360.0))

	//Waktu Kontak U3

	g.jdSolarEclipseU3TD = Ptr(g.se.Mf.Floor(g.jde2-0.5) + 0.5 + u3TD/24.0)

	g.jdSolarEclipseU3UT = Ptr(g.se.Mf.Floor(g.jde2-0.5) + 0.5 + u3UT/24.0)
}

func (g *solarEclipseGlobalContacts) contactU4() {
	// ===============================
	// U4
	// ===============================

	xU4 := 0.0
	yU4 := 0.0
	dU4 := 0.0
	muU4 := 0.0
	xpU4 := 0.0
	ypU4 := 0.0
	l2U4 := 0.0
	omU4 := 0.0
	msU4 := 0.0
	y1U4 := 0.0
	m1U4 := 0.0
	roU4 := 0.0
	n2U4 := 0.0
	nsU4 := 0.0
	psU4 := 0.0

	tuU4 := 0.0
	tU4 := 0.0

	tU4 += tuU4

	for i := 1; i <= 5; i++ {
		xU4 =
			g.x[0] +
				g.x[1]*tU4 +
				g.x[2]*tU4*tU4 +
				g.x[3]*tU4*tU4*tU4 +
				g.x[4]*tU4*tU4*tU4*tU4

		yU4 =
			g.y[0] +
				g.y[1]*tU4 +
				g.y[2]*tU4*tU4 +
				g.y[3]*tU4*tU4*tU4 +
				g.y[4]*tU4*tU4*tU4*tU4

		dU4 =
			g.d[0] +
				g.d[1]*tU4 +
				g.d[2]*tU4*tU4 +
				g.d[3]*tU4*tU4*tU4 +
				g.d[4]*tU4*tU4*tU4*tU4

		muU4 =
			g.mu[0] +
				g.mu[1]*tU4 +
				g.mu[2]*tU4*tU4 +
				g.mu[3]*tU4*tU4*tU4 +
				g.mu[4]*tU4*tU4*tU4*tU4

		xpU4 =
			g.x[1] +
				2*g.x[2]*tU4 +
				3*g.x[3]*tU4*tU4 +
				4*g.x[4]*tU4*tU4*tU4

		ypU4 =
			g.y[1] +
				2*g.y[2]*tU4 +
				3*g.y[3]*tU4*tU4 +
				4*g.y[4]*tU4*tU4*tU4

		l2U4 =
			g.l2[0] +
				g.l2[1]*tU4 +
				g.l2[2]*tU4*tU4 +
				g.l2[3]*tU4*tU4*tU4 +
				g.l2[4]*tU4*tU4*tU4*tU4

		omU4 = SafeMath.SafeDiv(
			1.0,
			SafeMath.Sqrt(1-g.e2*math.Cos(g.se.Mf.Rad(dU4))*math.Cos(g.se.Mf.Rad(dU4))), 0.0)

		msU4 = SafeMath.Sqrt(xU4*xU4 + yU4*yU4)

		y1U4 = yU4 * omU4
		m1U4 = SafeMath.Sqrt(xU4*xU4 + y1U4*y1U4)
		roU4 = SafeMath.SafeDiv(msU4, m1U4, 0.0)

		n2U4 = xpU4*xpU4 + ypU4*ypU4
		nsU4 = SafeMath.Sqrt(n2U4)

		if l2U4 < 0.0 {
			psU4 = SafeMath.Asin(
				SafeMath.SafeDiv((xU4*ypU4 - xpU4*yU4), (nsU4 * (l2U4 - roU4)), 0.0))
		} else {
			psU4 = SafeMath.Asin(
				SafeMath.SafeDiv((xU4*ypU4 - xpU4*yU4), (nsU4 * (l2U4 + roU4)), 0.0))
		}

		if l2U4 < 0.0 {
			tuU4 =
				SafeMath.SafeDiv((roU4-l2U4), nsU4, 0.0)*math.Cos(psU4) -
					SafeMath.SafeDiv((xU4*xpU4+yU4*ypU4), (nsU4*nsU4), 0.0)
		} else {
			tuU4 =
				SafeMath.SafeDiv((roU4+l2U4), nsU4, 0.0)*math.Cos(psU4) -
					SafeMath.SafeDiv((xU4*xpU4+yU4*ypU4), (nsU4*nsU4), 0.0)
		}

		tU4 = tU4 + tuU4
	}

	u4TD := g.se.Mf.Mod(g.t0+tU4, 24.0)
	u4UT := g.se.Mf.Mod(u4TD-g.dt/3600.0, 24.0)

	// Koordinat saat kontak U4

	d1U4 := g.se.Mf.Deg(
		math.Atan(
			SafeMath.SafeDiv(
				(math.Sin(g.se.Mf.Rad(dU4))),
				(math.Cos(g.se.Mf.Rad(dU4)) * g.ba), 0.0)))

	rhU4 := SafeMath.Sqrt(
		math.Sin(g.se.Mf.Rad(dU4))*math.Sin(g.se.Mf.Rad(dU4)) +
			(math.Cos(g.se.Mf.Rad(dU4))*g.ba)*(math.Cos(g.se.Mf.Rad(dU4))*g.ba))

	yIU4 := SafeMath.SafeDiv(yU4, rhU4, 0.0)
	mIU4 := SafeMath.Sqrt(xU4*xU4 + yIU4*yIU4)

	x1U4 := SafeMath.SafeDiv(xU4, mIU4, 0.0)
	y2U4 := SafeMath.SafeDiv(yIU4, mIU4, 0.0)

	pi1U4 := g.se.Mf.Deg(SafeMath.Asin(y2U4 * math.Cos(g.se.Mf.Rad(d1U4))))

	g.piU4 = Ptr(g.se.Mf.Deg(math.Atan(g.ab * math.Tan(g.se.Mf.Rad(pi1U4)))))

	x2U4 := -y2U4 * math.Sin(g.se.Mf.Rad(dU4))

	haU4 := g.se.Mf.Mod(g.se.Mf.Deg(math.Atan2(x1U4, x2U4)), 360.0)

	caU4 := haU4 - muU4 + (0.004178 * g.dt)

	if caU4 > 180 {
		g.ldU4 = Ptr(caU4 - 360)
	} else if caU4 < -180 {
		g.ldU4 = Ptr(caU4 + 360)
	} else {
		g.ldU4 = Ptr(caU4)
	}

	// Azimuth dan Altitude saat kontak U4

	g.altU4 = Ptr(g.se.Mf.Deg(SafeMath.Asin(math.Sin(g.se.Mf.Rad(*g.piU4))*math.Sin(g.se.Mf.Rad(dU4)) + math.Cos(g.se.Mf.Rad(*g.piU4))*math.Cos(g.se.Mf.Rad(dU4))*math.Cos(g.se.Mf.Rad(haU4)))))

	g.azmU4 = Ptr(g.se.Mf.Mod(g.se.Mf.Deg(math.Atan2(math.Sin(g.se.Mf.Rad(haU4)), math.Cos(g.se.Mf.Rad(haU4))*math.Sin(g.se.Mf.Rad(*g.piU4))-math.Tan(g.se.Mf.Rad(dU4))*math.Cos(g.se.Mf.Rad(*g.piU4))))+180, 360.0))

	//Waktu Kontak U4

	g.jdSolarEclipseU4TD = Ptr(g.se.Mf.Floor(g.jde2-0.5) + 0.5 + u4TD/24.0)

	g.jdSolarEclipseU4UT = Ptr(g.se.Mf.Floor(g.jde2-0.5) + 0.5 + u4UT/24.0)
}

func (g *solarEclipseGlobalContacts) contactC1() {
	// ===============================
	// C1
	// ===============================

	xC1 := 0.0
	yC1 := 0.0
	dC1 := 0.0
	muC1 := 0.0
	xpC1 := 0.0
	ypC1 := 0.0
	omC1 := 0.0
	uC1 := 0.0
	vC1 := 0.0
	aC1 := 0.0
	bC1 := 0.0
	n2C1 := 0.0
	nsC1 := 0.0
	psC1 := 0.0
	tuC1 := 0.0
	tC1 := 0.0

	tC1 += tuC1

	for i := 1; i <= 5; i++ {
		xC1 =
			g.x[0] +
				g.x[1]*tC1 +
				g.x[2]*tC1*tC1 +
				g.x[3]*tC1*tC1*tC1 +
				g.x[4]*tC1*tC1*tC1*tC1

		yC1 =
			g.y[0] +
				g.y[1]*tC1 +
				g.y[2]*tC1*tC1 +
				g.y[3]*tC1*tC1*tC1 +
				g.y[4]*tC1*tC1*tC1*tC1

		dC1 =
			g.d[0] +
				g.d[1]*tC1 +
				g.d[2]*tC1*tC1 +
				g.d[3]*tC1*tC1*tC1 +
				g.d[4]*tC1*tC1*tC1*tC1

		muC1 =
			g.mu[0] +
				g.mu[1]*tC1 +
				g.mu[2]*tC1*tC1 +
				g.mu[3]*tC1*tC1*tC1 +
				g.mu[4]*tC1*tC1*tC1*tC1

		xpC1 =
			g.x[1] +
				2*g.x[2]*tC1 +
				3*g.x[3]*tC1*tC1 +
				4*g.x[4]*tC1*tC1*tC1

		ypC1 =
			g.y[1] +
				2*g.y[2]*tC1 +
				3*g.y[3]*tC1*tC1 +
				4*g.y[4]*tC1*tC1*tC1

		omC1 = SafeMath.SafeDiv(
			1.0,
			SafeMath.Sqrt(1-g.e2*math.Cos(g.se.Mf.Rad(dC1))*math.Cos(g.se.Mf.Rad(dC1))), 0.0)

		uC1 = xC1
		vC1 = yC1 * omC1
		aC1 = xpC1
		bC1 = ypC1 * omC1

		n2C1 = aC1*aC1 + bC1*bC1
		nsC1 = SafeMath.Sqrt(n2C1)

		psC1 = SafeMath.SafeDiv((aC1*vC1 - uC1*bC1), nsC1, 0.0)

		tuC1 =
			-SafeMath.SafeDiv(uC1*aC1+vC1*bC1, n2C1, 0.0) -
				SafeMath.SafeDiv(SafeMath.Sqrt(1-psC1*psC1), nsC1, 0.0)

		tC1 = tC1 + tuC1
	}

	c1TD := g.se.Mf.Mod(g.t0+tC1, 24.0)
	c1UT := g.se.Mf.Mod(c1TD-g.dt/3600.0, 24.0)

	// Koordinat saat kontak C1

	d1C1 := g.se.Mf.Deg(
		math.Atan(
			SafeMath.SafeDiv(math.Sin(g.se.Mf.Rad(dC1)), (math.Cos(g.se.Mf.Rad(dC1)) * g.ba), 0.0)))

	rhC1 := SafeMath.Sqrt(
		math.Sin(g.se.Mf.Rad(dC1))*math.Sin(g.se.Mf.Rad(dC1)) +
			(math.Cos(g.se.Mf.Rad(dC1))*g.ba)*(math.Cos(g.se.Mf.Rad(dC1))*g.ba))

	yIC1 := SafeMath.SafeDiv(yC1, rhC1, 0.0)
	mIC1 := SafeMath.Sqrt(xC1*xC1 + yIC1*yIC1)

	x1C1 := SafeMath.SafeDiv(xC1, mIC1, 0.0)
	y2C1 := SafeMath.SafeDiv(yIC1, mIC1, 0.0)

	pi1C1 := g.se.Mf.Deg(SafeMath.Asin(y2C1 * math.Cos(g.se.Mf.Rad(d1C1))))

	g.piC1 = Ptr(g.se.Mf.Deg(math.Atan(g.ab * math.Tan(g.se.Mf.Rad(pi1C1)))))

	x2C1 := -y2C1 * math.Sin(g.se.Mf.Rad(dC1))

	haC1 := g.se.Mf.Mod(g.se.Mf.Deg(math.Atan2(x1C1, x2C1)), 360.0)

	caC1 := haC1 - muC1 + (0.004178 * g.dt)

	if caC1 > 180 {
		g.ldC1 = Ptr(caC1 - 360)
	} else if caC1 < -180 {
		g.ldC1 = Ptr(caC1 + 360)
	} else {
		g.ldC1 = Ptr(caC1)
	}

	// Azimuth dan Altitude saat kontak C1

	g.altC1 = Ptr(g.se.Mf.Deg(SafeMath.Asin(math.Sin(g.se.Mf.Rad(*g.piC1))*math.Sin(g.se.Mf.Rad(dC1)) + math.Cos(g.se.Mf.Rad(*g.piC1))*math.Cos(g.se.Mf.Rad(dC1))*math.Cos(g.se.Mf.Rad(haC1)))))

	g.azmC1 = Ptr(g.se.Mf.Mod(g.se.Mf.Deg(math.Atan2(math.Sin(g.se.Mf.Rad(haC1)), math.Cos(g.se.Mf.Rad(haC1))*math.Sin(g.se.Mf.Rad(*g.piC1))-math.Tan(g.se.Mf.Rad(dC1))*math.Cos(g.se.Mf.Rad(*g.piC1))))+180, 360.0))

	//Waktu Kontak C1

	g.jdSolarEclipseC1TD = Ptr(g.se.Mf.Floor(g.jde2-0.5) + 0.5 + c1TD/24.0)

	g.jdSolarEclipseC1UT = Ptr(g.se.Mf.Floor(g.jde2-0.5) + 0.5 + c1UT/24.0)
}

func (g *solarEclipseGlobalContacts) contactC2() {
	// ===============================
	// C2
	// ===============================

	xC2 := 0.0
	yC2 := 0.0
	dC2 := 0.0
	muC2 := 0.0
	xpC2 := 0.0
	ypC2 := 0.0
	omC2 := 0.0
	uC2 := 0.0
	vC2 := 0.0
	aC2 := 0.0
	bC2 := 0.0
	n2C2 := 0.0
	nsC2 := 0.0
	psC2 := 0.0
	tuC2 := 0.0
	tC2 := 0.0

	tC2 += tuC2

	for i := 1; i <= 5; i++ {
		xC2 =
			g.x[0] +
				g.x[1]*tC2 +
				g.x[2]*tC2*tC2 +
				g.x[3]*tC2*tC2*tC2 +
				g.x[4]*tC2*tC2*tC2*tC2

		yC2 =
			g.y[0] +
				g.y[1]*tC2 +
				g.y[2]*tC2*tC2 +
				g.y[3]*tC2*tC2*tC2 +
				g.y[4]*tC2*tC2*tC2*tC2

		dC2 =
			g.d[0] +
				g.d[1]*tC2 +
				g.d[2]*tC2*tC2 +
				g.d[3]*tC2*tC2*tC2 +
				g.d[4]*tC2*tC2*tC2*tC2

		muC2 =
			g.mu[0] +
				g.mu[1]*tC2 +
				g.mu[2]*tC2*tC2 +
				g.mu[3]*tC2*tC2*tC2 +
				g.mu[4]*tC2*tC2*tC2*tC2

		xpC2 =
			g.x[1] +
				2*g.x[2]*tC2 +
				3*g.x[3]*tC2*tC2 +
				4*g.x[4]*tC2*tC2*tC2

		ypC2 =
			g.y[1] +
				2*g.y[2]*tC2 +
				3*g.y[3]*tC2*tC2 +
				4*g.y[4]*tC2*tC2*tC2

		omC2 = SafeMath.SafeDiv(
			1.0,
			SafeMath.Sqrt(1-g.e2*math.Cos(g.se.Mf.Rad(dC2))*math.Cos(g.se.Mf.Rad(dC2))), 0.0)

		uC2 = xC2
		vC2 = yC2 * omC2
		aC2 = xpC2
		bC2 = ypC2 * omC2

		n2C2 = aC2*aC2 + bC2*bC2
		nsC2 = SafeMath.Sqrt(n2C2)

		psC2 = SafeMath.SafeDiv((aC2*vC2 - uC2*bC2), nsC2, 0.0)

		tuC2 =
			SafeMath.SafeDiv(-(uC2*aC2+vC2*bC2), n2C2, 0.0) +
				SafeMath.Sqrt(1-psC2*psC2)/nsC2

		tC2 = tC2 + tuC2
	}

	c2TD := g.se.Mf.Mod(g.t0+tC2, 24.0)
	c2UT := g.se.Mf.Mod(c2TD-g.dt/3600.0, 24.0)

	// Koordinat saat kontak C2

	d1C2 := g.se.Mf.Deg(
		math.Atan(
			SafeMath.SafeDiv(math.Sin(g.se.Mf.Rad(dC2)), (math.Cos(g.se.Mf.Rad(dC2)) * g.ba), 0.0)))

	rhC2 := SafeMath.Sqrt(
		math.Sin(g.se.Mf.Rad(dC2))*math.Sin(g.se.Mf.Rad(dC2)) +
			(math.Cos(g.se.Mf.Rad(dC2))*g.ba)*(math.Cos(g.se.Mf.Rad(dC2))*g.ba))

	yIC2 := SafeMath.SafeDiv(yC2, rhC2, 0.0)

	mIC2 := SafeMath.Sqrt(xC2*xC2 + yIC2*yIC2)

	x1C2 := SafeMath.SafeDiv(xC2, mIC2, 0.0)
	y2C2 := SafeMath.SafeDiv(yIC2, mIC2, 0.0)

	pi1C2 := g.se.Mf.Deg(SafeMath.Asin(y2C2 * math.Cos(g.se.Mf.Rad(d1C2))))

	g.piC2 = Ptr(g.se.Mf.Deg(math.Atan(g.ab * math.Tan(g.se.Mf.Rad(pi1C2)))))

	x2C2 := -y2C2 * math.Sin(g.se.Mf.Rad(dC2))

	haC2 := g.se.Mf.Mod(g.se.Mf.Deg(math.Atan2(x1C2, x2C2)), 360.0)

	caC2 := haC2 - muC2 + (0.004178 * g.dt)

	if caC2 > 180 {
		g.ldC2 = Ptr(caC2 - 360)
	} else if caC2 < -180 {
		g.ldC2 = Ptr(caC2 + 360)
	} else {
		g.ldC2 = Ptr(caC2)
	}

	// Azimuth dan Altitude saat kontak C2

	g.altC2 = Ptr(g.se.Mf.Deg(SafeMath.Asin(math.Sin(g.se.Mf.Rad(*g.piC2))*math.Sin(g.se.Mf.Rad(dC2)) + math.Cos(g.se.Mf.Rad(*g.piC2))*math.Cos(g.se.Mf.Rad(dC2))*math.Cos(g.se.Mf.Rad(haC2)))))

	g.azmC2 = Ptr(g.se.Mf.Mod(g.se.Mf.Deg(math.Atan2(math.Sin(g.se.Mf.Rad(haC2)), math.Cos(g.se.Mf.Rad(haC2))*math.Sin(g.se.Mf.Rad(*g.piC2))-math.Tan(g.se.Mf.Rad(dC2))*math.Cos(g.se.Mf.Rad(*g.piC2))))+180, 360.0))

	//Waktu Kontak C2

	g.jdSolarEclipseC2TD = Ptr(g.se.Mf.Floor(g.jde2-0.5) + 0.5 + c2TD/24.0)

	g.jdSolarEclipseC2UT = Ptr(g.se.Mf.Floor(g.jde2-0.5) + 0.5 + c2UT/24.0)
}
