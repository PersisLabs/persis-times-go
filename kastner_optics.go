package persistimes

import "math"

// KastnerOptics: port KastnerOptics (extras/kastner.ts): faktor koreksi optik (VB: fkl* untuk langit latar, fkh*
// untuk hilal). Urutan di Form33: n, t, Ds/D, usia, D, M, (θs hanya untuk hilal). Nilai nol BUKAN default; pakai
// NewKastnerOptics untuk default Java.
type KastnerOptics struct {
	N      float64 `json:"n"`      // jumlah permukaan optik
	T      float64 `json:"t"`      // faktor transmisi per permukaan
	DsD    float64 `json:"dsD"`    // rasio obstruksi sekunder Ds/D
	Usia   float64 `json:"usia"`   // usia pengamat (tahun)
	D      float64 `json:"d"`      // diameter objektif (mm)
	M      float64 `json:"m"`      // perbesaran
	ThetaS float64 `json:"thetaS"` // seeing (detik busur), dipakai untuk Fr hilal
}

// NewKastnerOptics: semua nilai default: n 6, t 0,95, dsD 0, usia 23, d 66, m 50, thetaS 3.
func NewKastnerOptics() KastnerOptics {
	return KastnerOptics{N: 6, T: 0.95, DsD: 0, Usia: 23, D: 66, M: 50, ThetaS: 3}
}

func (o KastnerOptics) Ft() float64 {
	return 1 / (math.Pow(o.T, o.N) * (1 - o.DsD*o.DsD))
}

// De: diameter pupil mata (mm) menurut usia.
func (o KastnerOptics) De() float64 {
	return 7 * math.Exp(-0.5*math.Pow(o.Usia/100, 2))
}

// Dm: diameter exit pupil.
func (o KastnerOptics) Dm() float64 {
	return o.D / o.M
}

func (o KastnerOptics) Fp() float64 {
	if o.De() < o.Dm() {
		return math.Pow(o.D/(o.M*o.De()), 2)
	}
	return 1.0
}

func (o KastnerOptics) Fa() float64 {
	return math.Pow(o.De()/o.D, 2)
}

func (o KastnerOptics) Fm() float64 {
	return o.M * o.M
}

func (o KastnerOptics) Fr() float64 {
	x := 2 * o.M * o.ThetaS
	if x > 900 {
		return math.Sqrt(x / 900)
	}
	return 1.0
}
