package persistimes

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Port extras/Internal.java (extras/internal.ts): semantik Dart tambahan yang tidak ada di dart.go serta utilitas
// tanggal sipil (bebas zona waktu mesin; semua lewat time.Time UTC tanpa jam).

// extrasJsWs: kelas karakter \s JavaScript/Dart (sintaks RE2). \s Go hanya ASCII.
const extrasJsWs = `[\t\n\x{000B}\f\r \x{00A0}\x{1680}\x{2000}-\x{200A}\x{2028}\x{2029}\x{202F}\x{205F}\x{3000}\x{FEFF}]`

// extrasJsWsInner: isi kelas extrasJsWs tanpa kurung siku (untuk digabung ke kelas lain).
const extrasJsWsInner = `\t\n\x{000B}\f\r \x{00A0}\x{1680}\x{2000}-\x{200A}\x{2028}\x{2029}\x{202F}\x{205F}\x{3000}\x{FEFF}`

var extrasJsInt = regexp.MustCompile(`^` + extrasJsWs + `*([+-]?[0-9]+)`)

// extrasCjdnEpoch: CJDN 1 Jan 1970.
const extrasCjdnEpoch = 2440588

// extrasDclamp adalah Dart num.clamp(lo, hi): NaN.clamp(lo, hi) menghasilkan hi; lo NaN menghasilkan lo.
func extrasDclamp(x, lo, hi float64) float64 {
	if lo != lo {
		return lo
	}
	if x < lo {
		return lo
	}
	if x > hi || x != x {
		return hi
	}
	return x
}

// extrasUtcDate: tanggal sipil dengan nilai di luar rentang dinormalkan (seperti JS/Dart).
func extrasUtcDate(tahun, bulan, tanggal int) time.Time {
	return time.Date(tahun, time.January, 1, 0, 0, 0, 0, time.UTC).AddDate(0, bulan-1, 0).AddDate(0, 0, tanggal-1)
}

func extrasSipil(d time.Time) TanggalSipil {
	return TanggalSipil{Tahun: d.Year(), Bulan: int(d.Month()), Tanggal: d.Day()}
}

// extrasEpochDay: hari sejak 1 Jan 1970 (tanggal UTC tengah malam).
func extrasEpochDay(d time.Time) int {
	return int(d.Unix() / 86400)
}

// extrasNormalisasiTanggal: normalisasi tanggal sipil (mis. 32 Januari → 1 Februari), setara konstruktor DateTime(y, m, d)
// Dart.
func extrasNormalisasiTanggal(tahun, bulan, tanggal int) TanggalSipil {
	return extrasSipil(extrasUtcDate(tahun, bulan, tanggal))
}

// extrasTanggalKeCjdn: tanggal sipil → CJDN (Chronological Julian Day Number; 1 Jan 1970 = 2440588).
func extrasTanggalKeCjdn(tahun, bulan, tanggal int) int {
	return extrasEpochDay(extrasUtcDate(tahun, bulan, tanggal)) + extrasCjdnEpoch
}

// extrasCjdnKeTanggalSipil: CJDN → tanggal sipil.
func extrasCjdnKeTanggalSipil(cjdn int) TanggalSipil {
	return extrasSipil(time.Unix(int64(cjdn-extrasCjdnEpoch)*86400, 0).UTC())
}

// extrasIsoTanggal: format seperti DateTime(y, m, d).toIso8601String() Dart: yyyy-MM-ddT00:00:00.000.
func extrasIsoTanggal(t TanggalSipil) string {
	y := t.Tahun
	// Dart: tahun 0..9999 → 4 digit; di luar itu bertanda dan 6 digit.
	var ys string
	if y >= 0 && y <= 9999 {
		ys = extrasPad(y, 4)
	} else {
		sign := "+"
		if y < 0 {
			sign = "-"
			y = -y
		}
		ys = sign + extrasPad(y, 6)
	}
	return ys + "-" + extrasPad(t.Bulan, 2) + "-" + extrasPad(t.Tanggal, 2) + "T00:00:00.000"
}

func extrasPad(n, width int) string {
	return padStart(strconv.Itoa(n), width, '0')
}

// extrasIsJsWs: rune termasuk whitespace JS (\s)?
func extrasIsJsWs(r rune) bool {
	switch r {
	case '\t', '\n', '\v', '\f', '\r', ' ', 0x00A0, 0x1680, 0x2028, 0x2029, 0x202F, 0x205F, 0x3000, 0xFEFF:
		return true
	}
	return r >= 0x2000 && r <= 0x200A
}

// extrasJsTrim adalah String.prototype.trim() JavaScript (membuang whitespace Unicode, mis. NBSP).
func extrasJsTrim(s string) string {
	return strings.TrimFunc(s, extrasIsJsWs)
}

// extrasParseIntJs adalah Number.parseInt(s, 10) JavaScript: awalan bilangan bulat, NaN bila tidak ada.
func extrasParseIntJs(s string) float64 {
	m := extrasJsInt.FindStringSubmatch(s)
	if m == nil {
		return math.NaN()
	}
	v, _ := strconv.ParseFloat(m[1], 64)
	return v
}

// extrasCIWord: pola regex yang mencocokkan kata ASCII tanpa membedakan huruf besar/kecil, hanya ASCII (seperti
// CASE_INSENSITIVE Java / flag i JS tanpa u). (?i) Go juga melipat ſ/K (Kelvin) sehingga tidak dipakai.
func extrasCIWord(w string) string {
	var b strings.Builder
	for _, r := range w {
		lo, up := strings.ToLower(string(r)), strings.ToUpper(string(r))
		if lo == up {
			b.WriteString(regexp.QuoteMeta(string(r)))
		} else {
			b.WriteString("[" + up + lo + "]")
		}
	}
	return b.String()
}
