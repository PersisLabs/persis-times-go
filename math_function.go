package persistimes

import (
	"math"
	"strings"
)

// MathFunction: konversi sudut, modulo, pembulatan, dan format jam/derajat (port MathFunction Dart).
// Nilai nol siap dipakai: var mf persistimes.MathFunction.
type MathFunction struct{}

// Deg: radian → derajat.
func (MathFunction) Deg(x float64) float64 {
	return (x * 180.0) / math.Pi
}

// Rad: derajat → radian.
func (MathFunction) Rad(x float64) float64 {
	return (x * math.Pi) / 180.0
}

// Mod: a - m*floor(a/m); 0 bila input tidak valid.
func (MathFunction) Mod(a, m float64) float64 {
	if !isFinite(a) || !isFinite(m) || m == 0 {
		return 0.0
	}
	quotient := SafeMath.SafeDiv(a, m, 0.0)
	return a - m*math.Floor(quotient)
}

// Floor: 0 bila tidak berhingga.
func (MathFunction) Floor(value float64) float64 {
	if !isFinite(value) {
		return 0.0
	}
	return math.Floor(value)
}

func (MathFunction) Abs(x float64) float64 {
	return math.Abs(x)
}

func (MathFunction) Sign(x float64) float64 {
	if x > 0 {
		return 1
	}
	if x < 0 {
		return -1
	}
	return 0
}

// RoundDouble: x.toStringAsFixed(decimals).
func (MathFunction) RoundDouble(value float64, decimals int) string {
	return toFixed(value, decimals)
}

// Trunc: potong ke `decimals` desimal (Dart default 2).
func (MathFunction) Trunc(value, decimals float64) float64 {
	mod := math.Pow(10.0, decimals)
	return dartTrunc(value*mod) / mod
}

// RoundTo: pembulatan manual ala RoundTo (Dart default place 2); hasil string ala double.toString() Dart.
func (mf MathFunction) RoundTo(xDec, place float64) string {
	a := math.Pow(10.0, place)
	var h float64
	if xDec >= 0 {
		h = mf.Floor(xDec*a+0.5) / a
	} else {
		h = -mf.Floor(mf.Abs(xDec)*a+0.5) / a
	}
	return dartStr(h)
}

func (MathFunction) RoundUp(value, decimals float64) float64 {
	mod := math.Pow(10.0, decimals)
	return math.Ceil(value*mod) / mod
}

// Dhhms: jam desimal → "HH:MM:SS" (atau "HHMMSS", "MMSS", "HH:MM").
// Default Dart: optResult "HH:MM:SS", secDecPlaces 2, posNegSign "".
func (mf MathFunction) Dhhms(dHrs float64, optResult string, secDecPlaces int, posNegSign string) string {
	uDHrs := mf.Abs(dHrs)
	uHrs := mf.Floor(uDHrs)
	uDMin := (uDHrs - uHrs) * 60.0
	uMin := mf.Floor(uDMin)
	uDSec := (uDMin - uMin) * 60.0

	uSec := toFixed(uDSec, secDecPlaces)

	if parseFloat(uSec) == 60.0 {
		uSec = toFixed(0.0, secDecPlaces)
		uMin += 1.0
	}

	if uMin == 60.0 {
		uMin = 0.0
		uHrs += 1.0
	}

	h := dartTrunc(uHrs)
	m := dartTrunc(uMin)
	sHrs := jsStr(h)
	if h < 10 {
		sHrs = "0" + sHrs
	}
	sMin := jsStr(m)
	if m < 10 {
		sMin = "0" + sMin
	}
	sSec := uSec
	if parseFloat(uSec) < 10.0 {
		sSec = "0" + uSec
	}

	pns := ""
	if posNegSign == "+-" {
		if dHrs > 0.0 {
			pns = "+"
		} else if dHrs < 0.0 {
			pns = "-"
		}
	} else if dHrs < 0.0 {
		pns = "-"
	}

	switch optResult {
	case "HHMMSS":
		return pns + sHrs + "h " + sMin + "m " + sSec + "s"
	case "MMSS":
		return pns + sMin + "m " + sSec + "s"
	case "HH:MM":
		return pns + sHrs + ":" + sMin
	default:
		return pns + sHrs + ":" + sMin + ":" + sSec
	}
}

// Dhhm: jam desimal → "HH:MM" dengan menit dibulatkan.
// Default Dart: optResult "HH:MM", minDecPlaces 0, posNegSign "".
func (MathFunction) Dhhm(dHrs float64, optResult string, minDecPlaces int, posNegSign string) string {
	isNeg := dHrs < 0
	uDHrs := math.Abs(dHrs)

	hrs := math.Floor(uDHrs)
	decMin := (uDHrs - hrs) * 60.0

	var minsRounded float64
	if minDecPlaces == 0 {
		minsRounded = dartRound(decMin)
	} else {
		minsRounded = parseFloat(toFixed(decMin, minDecPlaces))
	}

	hrs2 := hrs
	mins := minsRounded
	if mins >= 60 {
		mins -= 60
		hrs2 += 1
	}

	sHrs := padStart(jsStr(hrs2), 2, '0')
	var sMin string
	if minDecPlaces == 0 {
		sMin = padStart(jsStr(dartTrunc(mins)), 2, '0')
	} else {
		sMin = padStart(toFixed(mins, minDecPlaces), 2+1+minDecPlaces, '0')
	}

	pns := ""
	if posNegSign == "+-" {
		if dHrs > 0 {
			pns = "+"
		}
		if dHrs < 0 {
			pns = "-"
		}
	} else if isNeg {
		pns = "-"
	}

	if optResult == "HHMM" {
		return pns + sHrs + "h " + sMin + "m"
	}
	return pns + sHrs + ":" + sMin
}

// Dddms: derajat desimal → derajat, menit, detik.
//
// optResult: "DMMSS" (default, juga ""), "DDMMSS", "DDDMMSS", "[D]", "[M]", "[S]", "D", "M", "S", "MSS", "DMM",
// "DDMM", "DDDMM", "DD", "DDD", "MM", "MMSS", "MS", "SS", "DM", "DMS". sdp: jumlah desimal detik (nil = 3).
// posNegSign: "", "+/-", "B"/"BUJUR" (BT/BB), "L"/"LINTANG" (LU/LS), "LON" (E/W), "LAT" (N/S).
func (MathFunction) Dddms(xDecDeg float64, optResult string, sdp *int, posNegSign string) string {
	absDecDeg := math.Abs(xDecDeg)
	absDeg := math.Floor(absDecDeg)
	absDecMin := (absDecDeg - absDeg) * 60.0
	absMin := math.Floor(absDecMin)
	absDecSec := (absDecMin - absMin) * 60.0

	places := 3
	if sdp != nil {
		places = *sdp
	}
	if places > 16 || places < -16 {
		places = 3
	}
	if places < 0 {
		places = -places
	}

	secStrFixed := toFixed(absDecSec, places)
	absSec := parseFloat(secStrFixed)

	if absSec == 60.0 {
		absMin += 1
	}
	if absMin == 60.0 {
		absMin = 0.0
		absDeg += 1
	}

	pns := ""
	lls := ""
	cleanPosNeg := strings.ToUpper(strings.ReplaceAll(posNegSign, " ", ""))

	switch cleanPosNeg {
	case "+/-", "-/+", "+-", "-+":
		if xDecDeg >= 0 {
			pns = "+"
		} else {
			pns = "-"
		}
	case "B", "BUJUR":
		lls = pick(xDecDeg >= 0, " BT", " BB")
	case "L", "LINTANG":
		lls = pick(xDecDeg >= 0, " LU", " LS")
	case "LON", "LONG", "LONGITUDE":
		lls = pick(xDecDeg >= 0, "E", "W")
	case "LAT", "LATITUDE":
		lls = pick(xDecDeg >= 0, "N", "S")
	default:
		pns = pick(xDecDeg >= 0, "", "-")
	}

	deg0 := jsStr(dartTrunc(absDeg))
	deg00 := padStart(deg0, 2, '0')
	deg000 := padStart(deg0, 3, '0')
	min0 := jsStr(dartTrunc(absMin))
	min00 := padStart(min0, 2, '0')

	secWidth := places + 3
	if places == 0 {
		secWidth = 2
	}
	sec00x := padStart(secStrFixed, secWidth, '0')

	switch strings.ToUpper(strings.ReplaceAll(optResult, " ", "")) {
	case "DDMMSS":
		return pns + deg00 + "° " + min00 + "’ " + sec00x + "”" + lls
	case "DDDMMSS":
		return pns + deg000 + "° " + min00 + "’ " + sec00x + "”" + lls
	case "[D]":
		return pns + deg0
	case "[M]":
		return pns + min0
	case "[S]":
		return pns + secStrFixed
	case "D":
		return pns + deg0 + "° " + lls
	case "M":
		return pns + min0 + "’ " + lls
	case "S":
		return pns + secStrFixed + "”" + lls
	case "MSS":
		return pns + min0 + "’ " + sec00x + "”" + lls
	case "DMM":
		return pns + deg0 + "° " + min00 + "’ " + lls
	case "DDMM":
		return pns + deg00 + "° " + min00 + "’ " + lls
	case "DDDMM":
		return pns + deg000 + "° " + min00 + "’ " + lls
	case "DD":
		return pns + deg00 + "° " + lls
	case "DDD":
		return pns + deg000 + "° " + lls
	case "MM":
		return pns + min00 + "’ " + lls
	case "MMSS":
		return pns + min00 + "’ " + sec00x + "”" + lls
	case "MS":
		return pns + min0 + "’ " + secStrFixed + "”" + lls
	case "SS":
		return pns + sec00x + "”" + lls
	case "DM":
		return pns + deg0 + "° " + min0 + "’ " + lls
	case "DMS":
		return pns + deg0 + "° " + min0 + "’ " + secStrFixed + "”" + lls
	default:
		return pns + deg0 + "° " + min00 + "’ " + sec00x + "”" + lls
	}
}

// Dddms2: format derajat versi 2: "DDMMSS" (default), "MMSS", "SS", "BBBT", "LULS".
// Default Dart: optResult "DDMMSS", sdp 2, posNegSign "".
func (mf MathFunction) Dddms2(dDeg float64, optResult string, sdp int, posNegSign string) string {
	uDDeg := mf.Abs(dDeg)
	uDeg := toFixed(mf.Floor(uDDeg), 0)
	uDMin := (uDDeg - parseFloat(uDeg)) * 60.0
	uMin := toFixed(mf.Floor(uDMin), 0)
	uDSec := (uDMin - parseFloat(uMin)) * 60.0
	uSec := toFixed(uDSec, sdp)

	if parseFloat(uSec) == 60.0 {
		uSec = toFixed(0.0, sdp)
		uMin = toFixed(parseFloat(uMin)+1.0, 0)
	}

	if parseFloat(uMin) == 60.0 {
		uMin = "0"
		uDeg = toFixed(parseFloat(uDeg)+1.0, 0)
	}

	pns := ""
	if posNegSign == "+-" {
		if dDeg > 0.0 {
			pns = "+"
		} else if dDeg < 0.0 {
			pns = "-"
		}
	} else if dDeg < 0.0 {
		pns = "-"
	}

	bbbt := pick(dDeg > 0.0, "BT", "BB")
	luls := pick(dDeg > 0.0, "LU", "LS")

	switch optResult {
	case "MMSS":
		return pns + uMin + "’ " + uSec + "”"
	case "SS":
		return pns + uSec + "”"
	case "BBBT":
		return pns + uDeg + "° " + uMin + "’ " + uSec + "” " + bbbt
	case "LULS":
		return pns + uDeg + "° " + uMin + "’ " + uSec + "” " + luls
	default:
		return pns + uDeg + "° " + uMin + "’ " + uSec + "”"
	}
}

// Interp5: interpolasi dari lima nilai tabular (optResult 0..4).
func (MathFunction) Interp5(xM2, xM1, x00, xP1, xP2 float64, optResult int) float64 {
	return interp5Core(xM1-xM2, x00-xM1, xP1-x00, xP2-xP1, x00, optResult)
}

// Interp5Angle: seperti Interp5 untuk sudut (selisih dimodulo 360).
func (mf MathFunction) Interp5Angle(xM2, xM1, x00, xP1, xP2 float64, optResult int) float64 {
	return interp5Core(
		mf.Mod(xM1-xM2, 360),
		mf.Mod(x00-xM1, 360),
		mf.Mod(xP1-x00, 360),
		mf.Mod(xP2-xP1, 360),
		x00,
		optResult)
}

// SafeNum: angka berhingga, selain itu nil.
func (MathFunction) SafeNum(v any) *float64 {
	var d float64
	switch x := v.(type) {
	case float64:
		d = x
	case float32:
		d = float64(x)
	case int:
		d = float64(x)
	case int64:
		d = float64(x)
	case *float64:
		if x == nil {
			return nil
		}
		d = *x
	default:
		return nil
	}
	if !isFinite(d) {
		return nil
	}
	return &d
}

func interp5Core(a, b, c, d, x00 float64, optResult int) float64 {
	e := b - a
	f := c - b
	g := d - c
	h := f - e
	j := g - f
	k := j - h
	switch optResult {
	case 1:
		return (b+c)/2 - (h+j)/12
	case 2:
		return f/2 - k/24
	case 3:
		return (h + j) / 12
	case 4:
		return k / 24
	default:
		return x00
	}
}

// pick adalah operator ternary untuk string.
func pick(cond bool, a, b string) string {
	if cond {
		return a
	}
	return b
}
