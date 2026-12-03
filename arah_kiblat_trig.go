package persistimes

import "math"

// CATATAN Go: math.Cos/math.Tan Go mereduksi argumen dengan π/4 tiga-bagian (Cody–Waite) sehingga di dekat kelipatan
// ganjil π/2 hasilnya meleset beberapa ULP (mis. math.Cos(π/2) = 6.123233995736757e-17, Java/V8 =
// 6.123233995736766e-17). BayanganQiblatHarian di lintang 0° memakai tan(90°)·cos(p) dengan p ≈ 90°, sehingga selisih
// itu membuat argumen acos keluar dari [-1, 1] (null di Go, angka di Dart). Helper berikut mereduksi argumen dengan
// konstanta π/2 berpresisi tinggi ala fdlibm (__ieee754_rem_pio2 kasus menengah), lalu memakai math.Sin/math.Cos pada
// sisa |y| ≤ π/4 (tanpa reduksi lagi), sehingga hasilnya sama dengan libm Java/V8.

const (
	arahKiblatInvPio2 = 6.36619772367581382433e-01
	arahKiblatPio2_1  = 1.57079632673412561417e+00
	arahKiblatPio2_1t = 6.07710050650619224932e-11
	arahKiblatPio2_2  = 6.07710050630396597660e-11
	arahKiblatPio2_2t = 2.02226624879595063154e-21
	arahKiblatPio2_3  = 2.02226624871116645580e-21
	arahKiblatPio2_3t = 8.47842766036889956997e-32
)

// arahKiblatRemPio2: x = n·π/2 + (y0 + y1), |y0 + y1| ≲ π/4. ok = false bila |x| terlalu besar untuk kasus menengah.
func arahKiblatRemPio2(x float64) (n int, y0, y1 float64, ok bool) {
	if math.IsNaN(x) || math.IsInf(x, 0) || math.Abs(x) > 1e6 {
		return 0, 0, 0, false
	}
	fn := math.Round(x * arahKiblatInvPio2)
	n = int(fn)
	r := x - fn*arahKiblatPio2_1
	w := fn * arahKiblatPio2_1t
	y0 = r - w
	_, ex := math.Frexp(x)
	_, ey := math.Frexp(y0)
	if ex-ey > 16 {
		t := r
		w = fn * arahKiblatPio2_2
		r = t - w
		w = fn*arahKiblatPio2_2t - ((t - r) - w)
		y0 = r - w
		_, ey = math.Frexp(y0)
		if ex-ey > 49 {
			t = r
			w = fn * arahKiblatPio2_3
			r = t - w
			w = fn*arahKiblatPio2_3t - ((t - r) - w)
			y0 = r - w
		}
	}
	y1 = (r - y0) - w
	return n, y0, y1, true
}

// arahKiblatCos: cos(x) dengan reduksi argumen berpresisi tinggi (lihat CATATAN Go di atas).
func arahKiblatCos(x float64) float64 {
	n, y0, y1, ok := arahKiblatRemPio2(x)
	if !ok {
		return math.Cos(x)
	}
	s := math.Sin(y0) + y1*math.Cos(y0)
	c := math.Cos(y0) - y1*math.Sin(y0)
	switch n & 3 {
	case 0:
		return c
	case 1:
		return -s
	case 2:
		return -c
	default:
		return s
	}
}

// arahKiblatTan: tan(x) dengan reduksi argumen berpresisi tinggi (lihat CATATAN Go di atas).
func arahKiblatTan(x float64) float64 {
	n, y0, y1, ok := arahKiblatRemPio2(x)
	if !ok {
		return math.Tan(x)
	}
	t := math.Tan(y0)
	t += y1 * (1 + t*t)
	if n&1 == 1 {
		return -1 / t
	}
	return t
}

// arahKiblatAtan: atan(x). Untuk |x| > tan(3π/8) math.Atan Go menghitung Pi/2 - atan(1/x) + Morebits dengan urutan
// pembulatan yang berbeda dari fdlibm (mis. atan(6.5e15) = 1.5707963267948963, Java/V8 = 1.5707963267948966); di sini
// dipakai bentuk fdlibm pio2_hi - (atan(1/x) - pio2_lo).
func arahKiblatAtan(x float64) float64 {
	const (
		tan3pio8 = 2.41421356237309504880
		pio2Hi   = 1.57079632679489655800e+00
		pio2Lo   = 6.12323399573676603587e-17
	)
	if math.IsNaN(x) {
		return x
	}
	ax := math.Abs(x)
	if ax <= tan3pio8 {
		return math.Atan(x)
	}
	var r float64
	if math.IsInf(ax, 1) {
		r = pio2Hi + pio2Lo
	} else {
		r = pio2Hi - (math.Atan(1/ax) - pio2Lo)
	}
	if x < 0 {
		return -r
	}
	return r
}
