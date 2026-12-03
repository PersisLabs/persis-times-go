package persistimes

import (
	"math"
	"math/big"
	"strconv"
	"strings"
)

// Helper semantik angka Dart/JS. Port Go menerjemahkan rumus baris per baris dari port TS/Java, jadi operasi yang
// perilakunya berbeda di Go (modulo, pembulatan, format angka) harus lewat helper ini.

// dartMod adalah Dart a % b: modulo Euclidean, hasil selalu >= 0.
func dartMod(a, b float64) float64 {
	r := math.Mod(a, b)
	if r < 0 {
		return r + math.Abs(b)
	}
	return r
}

// dartRound adalah Dart x.round() / roundToDouble(): .5 menjauhi nol.
func dartRound(x float64) float64 {
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return x
	}
	if x >= 0 {
		f := math.Floor(x)
		if x-f >= 0.5 {
			return f + 1.0
		}
		return f
	}
	c := math.Ceil(x)
	if c-x >= 0.5 {
		return c - 1.0
	}
	return c
}

// dartIdiv adalah Dart a ~/ b sebagai double (dipotong ke arah nol).
func dartIdiv(a, b float64) float64 {
	return dartTrunc(a / b)
}

// dartTrunc adalah Dart x.truncate() sebagai double (dipotong ke arah nol).
func dartTrunc(x float64) float64 {
	if x < 0 {
		return math.Ceil(x)
	}
	return math.Floor(x)
}

// dartToInt adalah Dart x.toInt(): dipotong ke arah nol; panic untuk NaN/±Inf seperti Dart (UnsupportedError).
// Dipakai untuk indeks slice.
func dartToInt(x float64) int {
	if math.IsNaN(x) || math.IsInf(x, 0) {
		panic("Unsupported operation: Infinity or NaN toInt: " + dartStr(x))
	}
	return int(x)
}

// dartStr adalah Dart double.toString() (juga interpolasi "$x" untuk double).
func dartStr(x float64) string {
	switch {
	case math.IsNaN(x):
		return "NaN"
	case math.IsInf(x, 1):
		return "Infinity"
	case math.IsInf(x, -1):
		return "-Infinity"
	case x == 0:
		if math.Signbit(x) {
			return "-0.0"
		}
		return "0.0"
	}
	neg := x < 0
	// Digit terpendek yang round-trip (ECMAScript Number::toString memilih kandidat terdekat, sama dengan strconv).
	e := strconv.FormatFloat(math.Abs(x), 'e', -1, 64) // d.ddddde±XX
	mant, expStr, _ := strings.Cut(e, "e")
	digits := strings.Replace(mant, ".", "", 1)
	exp, _ := strconv.Atoi(expStr)
	k := len(digits)
	n := exp + 1 // x = 0.digits × 10^n
	var out string
	switch {
	case k <= n && n <= 21:
		out = digits + strings.Repeat("0", n-k) + ".0"
	case 0 < n && n <= 21:
		out = digits[:n] + "." + digits[n:]
	case -6 < n && n <= 0:
		out = "0." + strings.Repeat("0", -n) + digits
	default:
		ee := n - 1
		out = digits[:1]
		if k > 1 {
			out += "." + digits[1:]
		}
		if ee >= 0 {
			out += "e+" + strconv.Itoa(ee)
		} else {
			out += "e-" + strconv.Itoa(-ee)
		}
	}
	if neg {
		return "-" + out
	}
	return out
}

// jsStr adalah JS String(x) / `${x}`: seperti dartStr tetapi bilangan bulat tanpa ".0".
func jsStr(x float64) string {
	s := dartStr(x)
	if s == "-0.0" {
		return "0"
	}
	return strings.TrimSuffix(s, ".0")
}

// isFiniteNum: bukan nil, bukan NaN, bukan ±Inf.
func isFiniteNum(x *float64) bool {
	return x != nil && isFinite(*x)
}

func isFinite(x float64) bool {
	return !math.IsNaN(x) && !math.IsInf(x, 0)
}

// toFixed adalah Dart x.toStringAsFixed(n) (= JS toFixed): pembulatan setengah menjauhi nol dari nilai biner eksak;
// notasi eksponen untuk |x| >= 1e21.
func toFixed(x float64, n int) string {
	switch {
	case math.IsNaN(x):
		return "NaN"
	case math.IsInf(x, 1):
		return "Infinity"
	case math.IsInf(x, -1):
		return "-Infinity"
	case math.Abs(x) >= 1e21:
		return dartStr(x)
	}
	// round(|x| × 10^n) dengan .5 ke atas, dihitung eksak dengan bilangan rasional.
	r := new(big.Rat).SetFloat64(math.Abs(x))
	scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil)
	r.Mul(r, new(big.Rat).SetInt(scale))
	r.Add(r, big.NewRat(1, 2))
	q := new(big.Int).Quo(r.Num(), r.Denom()) // floor (r >= 0)
	s := q.String()
	if n > 0 {
		if len(s) <= n {
			s = strings.Repeat("0", n-len(s)+1) + s
		}
		s = s[:len(s)-n] + "." + s[len(s)-n:]
	}
	if x < 0 {
		return "-" + s
	}
	return s
}

// padStart adalah JS s.padStart(width, pad) untuk teks ASCII.
func padStart(s string, width int, pad byte) string {
	if len(s) >= width {
		return s
	}
	return strings.Repeat(string(pad), width-len(s)) + s
}

// parseFloat adalah JS Number.parseFloat / Dart double.parse untuk keluaran toFixed/dartStr; NaN bila gagal.
func parseFloat(s string) float64 {
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		if ne, ok := err.(*strconv.NumError); ok && ne.Err == strconv.ErrRange {
			return v
		}
		return math.NaN()
	}
	return v
}

// dartClamp: Dart NaN.clamp(lo, hi) menghasilkan hi; selain itu clamp biasa.
func dartClamp(x, lo, hi float64) float64 {
	if math.IsNaN(x) {
		return hi
	}
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}

// dartClampInt adalah Dart int.clamp(lo, hi).
func dartClampInt(x, lo, hi int) int {
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}

// jsMin/jsMax adalah Math.min/Math.max JS (NaN menular). math.Min/Max Go juga menularkan NaN, tetapi
// membedakan ±0 dengan cara yang sama; dibungkus agar terjemahan konsisten.
func jsMin(a, b float64) float64 { return math.Min(a, b) }
func jsMax(a, b float64) float64 { return math.Max(a, b) }

// jsSign adalah Math.sign JS (±0 dan NaN dipertahankan).
func jsSign(x float64) float64 {
	switch {
	case x > 0:
		return 1
	case x < 0:
		return -1
	default:
		return x
	}
}

// Ptr mengembalikan pointer ke v; berguna untuk parameter opsional (*float64, *int, *bool).
func Ptr[T any](v T) *T { return &v }

// atoi adalah Java Integer.parseInt / Dart int.parse: panic bila bukan bilangan bulat (seperti exception Dart).
func atoi(s string) int {
	v, err := strconv.Atoi(s)
	if err != nil {
		panic("FormatException: " + s)
	}
	return v
}
