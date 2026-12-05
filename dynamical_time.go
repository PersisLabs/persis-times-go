package persistimes

import (
	"math"
	"sync/atomic"
)

// DynamicalTime: ΔT (selisih TD − UT) menurut polinom Espenak–Meeus (port DynamicalTime Dart).
// Nilai nol siap dipakai. Model ΔT dipilih untuk seluruh paket lewat DynamicalTimeSetModel.
type DynamicalTime struct{}

// DeltaTModel: model ΔT.
//   - DeltaTModelPersis (bawaan): identik dengan Dart persis_times 1.0.47, termasuk salah ketik koefisiennya.
//   - DeltaTModelKoreksi: polinom Espenak–Meeus dengan koefisien NASA yang benar, ditambah observasi IERS 1973–2027.
type DeltaTModel string

const (
	DeltaTModelPersis  DeltaTModel = "persis"
	DeltaTModelKoreksi DeltaTModel = "koreksi"
)

// dynamicalTimeKoreksi: true bila model aktif = DeltaTModelKoreksi (atomic agar aman dibaca lintas goroutine).
var dynamicalTimeKoreksi atomic.Bool

// DynamicalTimeSetModel: pilih model ΔT untuk seluruh paket (dipakai juga di dalam kalender, hisab, dan gerhana).
// Bawaan DeltaTModelPersis = identik dengan aplikasi PERSIS TIMES. DeltaTModelKoreksi = koefisien NASA yang benar +
// IERS. Pengaturan ini global untuk proses: ubah sebelum perhitungan dimulai, bukan di tengah perhitungan paralel.
// Nilai selain DeltaTModelKoreksi dianggap DeltaTModelPersis.
func DynamicalTimeSetModel(model DeltaTModel) {
	dynamicalTimeKoreksi.Store(model == DeltaTModelKoreksi)
}

// DynamicalTimeModel: model ΔT yang sedang aktif.
func DynamicalTimeModel() DeltaTModel {
	if dynamicalTimeKoreksi.Load() {
		return DeltaTModelKoreksi
	}
	return DeltaTModelPersis
}

// DeltaT: ΔT (detik) dengan koreksi percepatan pasang-surut di luar 1955–2005.
func (DynamicalTime) DeltaT(jd float64) float64 {
	if dynamicalTimeKoreksi.Load() {
		return deltaTKoreksi(jd, true)
	}
	dY, dltT := deltaTPolynomial(jd)
	if dY < 1955 || dY > 2005 {
		diff := dY - 1955
		return dltT + -0.000012932*(diff*diff)
	}
	return dltT
}

// DeltaT2: ΔT (detik) tanpa koreksi percepatan pasang-surut.
func (DynamicalTime) DeltaT2(jd float64) float64 {
	if dynamicalTimeKoreksi.Load() {
		return deltaTKoreksi(jd, false)
	}
	_, dltT := deltaTPolynomial(jd)
	return dltT
}

// DeltaTKoreksi: ΔT (detik) model DeltaTModelKoreksi (dengan koreksi pasang-surut), tanpa mengubah model aktif.
func (DynamicalTime) DeltaTKoreksi(jd float64) float64 {
	return deltaTKoreksi(jd, true)
}

// Jde: JD + ΔT (detik). Default Dart: deltaT 0.
func (DynamicalTime) Jde(jd, deltaT float64) float64 {
	return jd + deltaT/86400.0
}

func (DynamicalTime) Jc(jd float64) float64 {
	return (jd - 2451545) / 36525
}

func (DynamicalTime) Jce(jde float64) float64 {
	return (jde - 2451545) / 36525
}

func (DynamicalTime) Jm(jc float64) float64 {
	return jc / 10.0
}

func (DynamicalTime) Jme(jce float64) float64 {
	return jce / 10.0
}

// deltaTPolynomial: polinom ΔT Espenak–Meeus (NASA) tanpa koreksi percepatan pasang-surut.
func deltaTPolynomial(jd float64) (dY, dltT float64) {
	var julianDay JulianDay
	thnM := atoi(julianDay.Jdkm(jd, 0.0, "ThnM"))
	blnM := atoi(julianDay.Jdkm(jd, 0.0, "BlnM"))
	dY = float64(thnM) + (float64(blnM)-0.5)/12

	var ku float64

	if dY <= -500 {
		ku = (dY - 1820) / 100
		dltT = -20 + 32*(ku*ku)
	} else if dY > -500 && dY <= 500 {
		ku = dY / 100
		ku2 := ku * ku
		ku3 := ku2 * ku
		ku4 := ku3 * ku
		ku5 := ku4 * ku
		ku6 := ku5 * ku
		dltT = 10583.6 - 1014.41*ku + 33.78311*ku2 - 5.952053*ku3 - 0.1798452*ku4 + 0.022174192*ku5 + 0.0090316521*ku6
	} else if dY > 500 && dY <= 1600 {
		ku = (dY - 1000) / 100
		ku2 := ku * ku
		ku3 := ku2 * ku
		ku4 := ku3 * ku
		ku5 := ku4 * ku
		ku6 := ku5 * ku
		dltT = 1574.2 - 556.01*ku + 71.23472*ku2 + 0.319781*ku3 - 0.8503463*ku4 - 0.005050998*ku5 + 0.0083572073*ku6
	} else if dY > 1600 && dY <= 1700 {
		ku = (dY - 1600) / 100
		ku2 := ku * ku
		ku3 := ku2 * ku
		dltT = 120 - 98.08*ku - 153.2*ku2 + ku3/0.007129
	} else if dY > 1700 && dY <= 1800 {
		ku = (dY - 1700) / 100
		ku2 := ku * ku
		ku3 := ku2 * ku
		ku4 := ku3 * ku
		dltT = 8.83 + 16.03*ku - 59.285*ku2 + 133.36*ku3 - ku4/0.01174
	} else if dY > 1800 && dY <= 1860 {
		ku = (dY - 1800) / 100
		ku2 := ku * ku
		ku3 := ku2 * ku
		ku4 := ku3 * ku
		ku5 := ku4 * ku
		ku6 := ku5 * ku
		ku7 := ku6 * ku
		dltT = 13.72 - 33.2447*ku + 68.612*ku2 + 4111.6*ku3 - 37436*ku4 + 121272*ku5 - 1699000*ku6 + 87500*ku7
	} else if dY > 1860 && dY <= 1900 {
		ku = (dY - 1860) / 100
		ku2 := ku * ku
		ku3 := ku2 * ku
		ku4 := ku3 * ku
		ku5 := ku4 * ku
		dltT = 7.62 + 57.37*ku - 2517.54*ku2 + 16806.68*ku3 - 44736.24*ku4 + ku5/0.00000233174
	} else if dY > 1900 && dY <= 1920 {
		ku = (dY - 1900) / 100
		ku2 := ku * ku
		ku3 := ku2 * ku
		dltT = -2.79 + 149.4119*ku - 598.939*ku2 + 6196.6*ku3
	} else if dY > 1920 && dY <= 1941 {
		ku = (dY - 1920) / 100
		ku2 := ku * ku
		ku3 := ku2 * ku
		dltT = 21.2 + 84.493*ku - 761.0*ku2 + 2093.6*ku3
	} else if dY > 1941 && dY <= 1961 {
		ku = (dY - 1950) / 100
		ku2 := ku * ku
		ku3 := ku2 * ku
		dltT = 29.07 + 40.7*ku - ku2/0.0233 + ku3/0.002547
	} else if dY > 1961 && dY <= 1986 {
		ku = (dY - 1975) / 100
		ku2 := ku * ku
		ku3 := ku2 * ku
		dltT = 45.45 + 106.7*ku - ku2/0.026 - ku3/0.000718
	} else if dY > 1986 && dY <= 2005 {
		ku = (dY - 2000) / 100
		ku2 := ku * ku
		ku3 := ku2 * ku
		ku4 := ku3 * ku
		ku5 := ku4 * ku
		dltT = 63.86 + 33.45*ku - 603.74*ku2 + 1727.5*ku3 + 65181.4*ku4 + 237359.9*ku5
	} else if dY > 2005 && dY <= 2015 {
		ku = dY - 2005
		dltT = 64.69 + 0.293*ku
	} else if dY > 2015 && dY <= 3000 {
		ku = dY - 2015
		ku2 := ku * ku
		dltT = 67.62 + 0.3645*ku + 0.0039755*ku2
	} else {
		dltT = 0.0
	}
	return dY, dltT
}

// deltaTPolynomialKoreksi: polinom Espenak–Meeus (NASA, https://eclipse.gsfc.nasa.gov/SEhelp/deltatpoly2004.html)
// dengan koefisien benar. Versi Dart salah ketik di 1800–1860 (suku t⁶ ×10), 1860–1900 (suku t⁵ ×10), 1900–1920
// (suku t⁴ hilang), dan 1986–2005 (suku t⁴ ×10). Akibatnya ΔT 1800–1860 bernilai hingga −70.000 detik, sehingga awal
// bulan Hijriah 1246–1276 H bergeser. Di luar rentang itu nilainya sama dengan versi Dart.
func deltaTPolynomialKoreksi(jd float64) (dY, dltT float64) {
	dY, dltT = deltaTPolynomial(jd)
	if dY > 1800 && dY <= 1860 {
		t := dY - 1800
		dltT = 13.72 -
			0.332447*t +
			0.0068612*math.Pow(t, 2) +
			0.0041116*math.Pow(t, 3) -
			0.00037436*math.Pow(t, 4) +
			0.0000121272*math.Pow(t, 5) -
			0.0000001699*math.Pow(t, 6) +
			0.000000000875*math.Pow(t, 7)
	} else if dY > 1860 && dY <= 1900 {
		t := dY - 1860
		dltT = 7.62 + 0.5737*t - 0.251754*math.Pow(t, 2) + 0.01680668*math.Pow(t, 3) -
			0.0004473624*math.Pow(t, 4) + math.Pow(t, 5)/233174
	} else if dY > 1900 && dY <= 1920 {
		t := dY - 1900
		dltT = -2.79 + 1.494119*t - 0.0598939*math.Pow(t, 2) + 0.0061966*math.Pow(t, 3) - 0.000197*math.Pow(t, 4)
	} else if dY > 1986 && dY <= 2005 {
		t := dY - 2000
		dltT = 63.86 + 0.3345*t - 0.060374*math.Pow(t, 2) + 0.0017275*math.Pow(t, 3) + 0.000651814*math.Pow(t, 4) +
			0.00002373599*math.Pow(t, 5)
	}
	return dY, dltT
}

// dynamicalTimeIersFirst / dynamicalTimeIersTable: ΔT (detik) awal tahun 1973–2027 dari IERS/USNO (2027: prediksi
// IERS Bulletin A).
const dynamicalTimeIersFirst = 1973

var dynamicalTimeIersTable = [...]float64{
	43.37, 44.49, 45.48, 46.46, 47.52, 48.53, 49.59, 50.54, 51.38, 52.17, 52.96, 53.79, 54.34, 54.87, 55.32, 55.82,
	56.3, 56.86, 57.57, 58.31, 59.12, 59.98, 60.78, 61.63, 62.29, 62.97, 63.47, 63.83, 64.09, 64.3, 64.47, 64.57,
	64.69, 64.85, 65.15, 65.46, 65.78, 66.07, 66.32, 66.6, 66.91, 67.28, 67.64, 68.1, 68.59, 68.97, 69.22, 69.36,
	69.36, 69.29, 69.2, 69.18, 69.2, 69.2, 69.2,
}

const (
	dynamicalTimeIersLast = dynamicalTimeIersFirst + len(dynamicalTimeIersTable) - 1
	// dynamicalTimeIersBlendEnd: setelah tabel, selisih terhadap polinom diperkecil bertahap sampai tahun ini agar
	// tidak melompat.
	dynamicalTimeIersBlendEnd = 2050
)

// dynamicalTimeIers: interpolasi linear tabel IERS.
func dynamicalTimeIers(dY float64) float64 {
	tbl := dynamicalTimeIersTable
	i := min(int(math.Floor(dY-dynamicalTimeIersFirst)), len(tbl)-2)
	f := dY - dynamicalTimeIersFirst - float64(i)
	return tbl[i] + (tbl[i+1]-tbl[i])*f
}

// dynamicalTimeTidal: koreksi percepatan pasang-surut yang dipakai DeltaT di luar 1955–2005.
func dynamicalTimeTidal(dY float64) float64 {
	if dY < 1955 || dY > 2005 {
		diff := dY - 1955
		return -0.000012932 * (diff * diff)
	}
	return 0
}

// deltaTKoreksi: ΔT model koreksi; withTidal = sertakan koreksi pasang-surut (seperti DeltaT, bukan DeltaT2).
func deltaTKoreksi(jd float64, withTidal bool) float64 {
	dY, dltT := deltaTPolynomialKoreksi(jd)
	last := float64(dynamicalTimeIersLast)
	if dY >= dynamicalTimeIersFirst && dY <= last {
		return dynamicalTimeIers(dY)
	}
	tidal := func(y float64) float64 {
		if withTidal {
			return dynamicalTimeTidal(y)
		}
		return 0
	}
	model := dltT + tidal(dY)
	if dY > last && dY < dynamicalTimeIersBlendEnd {
		modelAtLast := 67.62 + 0.3645*(last-2015) + 0.0039755*math.Pow(last-2015, 2) + tidal(last)
		gap := dynamicalTimeIersTable[len(dynamicalTimeIersTable)-1] - modelAtLast
		return model + gap*(1-(dY-last)/(dynamicalTimeIersBlendEnd-last))
	}
	return model
}
