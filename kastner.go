package persistimes

import (
	"math"
	"regexp"
	"slices"
	"strings"
)

// Kastner: port extras/kastner.ts (kastner_calculator.dart, aplikasi PERSIS TIMES,
// lib/pages/almanak_page/services/) — Visibilitas Hilal Model Kastner (port Form32 VB.NET), dengan koreksi optik
// Schaefer untuk binokular/teleskop. Dm > 0 berarti hilal lebih terang dari ambang kontras.
type kastner struct{}

// Kastner: lihat kastner.
var Kastner kastner

// kastnerBulanHijri: nama bulan Hijriah (ejaan kanonik library).
var kastnerBulanHijri = [12]string{
	"Al-Muharram",
	"Shafar",
	"Rabiul Awwal",
	"Rabiul Akhir",
	"Jumadal Ula",
	"Jumadal Akhirah",
	"Rajab",
	"Syaban",
	"Ramadhan",
	"Syawal",
	"Zulqadah",
	"Zulhijjah",
}

// KastnerBulanHijri: nama bulan Hijriah versi Kastner (Java: K_BULAN_HIJRI). Salinan baru setiap pemanggilan.
func KastnerBulanHijri() []string {
	return slices.Clone(kastnerBulanHijri[:])
}

// KastnerAmbangDm: ambang "hilal pertama terlihat" (VB memakai Dm ≥ 1).
const KastnerAmbangDm = 1.0

// kastnerLn10: Math.LN10 JavaScript / math.ln10 Dart.
const kastnerLn10 = 2.302585092994046

const kastnerTidakDidukung = "Format kalimat tidak didukung."

var (
	kastnerPWilayah = regexp.MustCompile(`\b(` + extrasCIWord("KECAMATAN") + `|` + extrasCIWord("KELURAHAN") + `|` +
		extrasCIWord("DESA") + `|` + extrasCIWord("KABUPATEN") + `|` + extrasCIWord("KOTA") + `)\b` + extrasJsWs + `*`)
	kastnerPKoma  = regexp.MustCompile(extrasJsWs + `*,(` + extrasJsWs + `*,)+`)
	kastnerPSpasi = regexp.MustCompile(extrasJsWs + `{2,}`)
	kastnerPTepi  = regexp.MustCompile(`^[,` + extrasJsWsInner + `]+|[,` + extrasJsWsInner + `]+$`)
)

// KastnerModeLabel: label tampilan mode (KastnerModeX.label). Nilai tidak dikenal → panic (Java:
// IllegalArgumentException).
func (kastner) KastnerModeLabel(mode KastnerMode) string {
	switch mode {
	case KastnerModeKasatMata:
		return "Kasat Mata"
	case KastnerModeBinokular:
		return "Binokular"
	case KastnerModeTeleskop:
		return "Teleskop"
	}
	panic("IllegalArgumentException: " + string(mode))
}

func kastnerLog10(x float64) float64 {
	return math.Log(x) / kastnerLn10
}

func kastnerRad(deg float64) float64 {
	return (deg * math.Pi) / 180.0
}

// GabungkanKata: port persis VB GabungkanKata: "INDONESIA Bandung" → "BANDUNG, INDONESIA".
//
// CATATAN Go: strings.ToUpper memetakan per rune (ß tetap ß), sedangkan Java/JS toUpperCase memakai special casing
// (ß → SS); hanya berbeda untuk huruf seperti itu.
func (kastner) GabungkanKata(kalimat string) string {
	kata := strings.Split(kalimat, " ")
	switch len(kata) {
	case 2:
		return strings.ToUpper(kata[1]) + ", " + kata[0]
	case 3:
		return strings.ToUpper(kata[1]) + " " + kata[2] + ", " + kata[0]
	case 4:
		return strings.ToUpper(kata[1]) + " " + kata[2] + " " + kata[3] + ", " + kata[0]
	default:
		return kastnerTidakDidukung
	}
}

// LokasiUntukJudul: judul grafik: pakai GabungkanKata, tetapi bila format tidak didukung tampilkan nama aslinya.
func (k kastner) LokasiUntukJudul(raw string) string {
	out := extrasJsTrim(raw)
	if !strings.Contains(out, ",") {
		r := k.GabungkanKata(out)
		if r != kastnerTidakDidukung {
			out = r
		}
	}
	out = kastnerPWilayah.ReplaceAllLiteralString(out, "")
	out = kastnerPKoma.ReplaceAllLiteralString(out, ",")
	out = kastnerPSpasi.ReplaceAllLiteralString(out, " ")
	out = kastnerPTepi.ReplaceAllLiteralString(out, "")
	return extrasJsTrim(out)
}

// kastnerLogLAt: kecerahan langit latar Log L pada jarak zenit z.
func kastnerLogLAt(z, relAzm, sunDep float64) float64 {
	return -1*(7.5e-5*z+5.05e-3)*relAzm + (3.67e-4*z-0.458)*sunDep + 9.17e-3*z + 3.525
}

// HitungKastner: hitung kurva Dm Kastner per menit sejak ghurub. Mengembalikan *StateError bila Matahari tidak
// terbenam pada tanggal/lokasi itu.
func (k kastner) HitungKastner(inp KastnerInput) (KastnerResult, error) {
	obs := inp.Obs
	lat := obs.Lat
	lon := obs.Lon
	elev := obs.Elev
	pres := obs.Pres
	temp := obs.Temp

	var mo MoonFunction
	var sn SunFunction
	var dt DynamicalTime
	var jdc JulianDay
	var mf MathFunction

	// Ijtimak geosentris & ghurub (urutan sama dengan VB)
	jdNM := mo.GeocentricConjunction(inp.BlnH, inp.ThnH, 0.0, "Ijtima")
	dltT := dt.DeltaT(math.Floor(jdNM) + 0.5)
	jdNM2 := mo.GeocentricConjunction(inp.BlnH, inp.ThnH, dltT, "Ijtima")
	jdGS := sn.JdGhurubSyams(jdNM2+float64(inp.TambahHari), lat, lon, elev, obs.Tz)
	if jdGS == 0.0 {
		return KastnerResult{}, &StateError{Message: "Matahari tidak terbenam pada tanggal/lokasi ini."}
	}
	jamGrb := parseFloat(jdc.Jdkm(jdGS, obs.Tz, "JAMDES"))
	masehi := jdc.Jdkm(jdGS, obs.Tz, "THNMHYNS")

	// Fb: teleskop = √2, binokular = 2 (saling meniadakan di Dm).
	fb := math.Sqrt(2)
	if inp.Mode == KastnerModeBinokular {
		fb = 2.0
	}

	stepHari := 1.0 / 1440 // 1 menit
	jd := jdGS

	twSipil := -1
	twNaut := -1
	twAstro := -1
	firstMin := [3]int{-1, -1, -1}
	maxMin := [3]int{-1, -1, -1}
	maxDm := [3]float64{-math.MaxFloat64, -math.MaxFloat64, -math.MaxFloat64}
	turun := [3]bool{}
	found90 := false

	menit := []int{}
	dmList := [][]float64{{}, {}, {}}

	for i := 0; i <= inp.JumlahMenit; i++ {
		// CATATAN: opsi altitude 'htac' tidak dikenal library → diam-diam jatuh ke 'htc' (tanpa refraksi).
		altM := mo.MoonTopocentricAltitude(jd, dltT, lon, lat, elev, pres, temp, "htac")
		mz := 90 - altM
		sunAltV := sn.SunTopocentricAltitude(jd, dltT, lon, lat, elev, pres, temp, "htac")
		sunDep := -1 * sunAltV
		relAzm := math.Abs(
			mo.MoonTopocentricAzimuth(jd, dltT, lon, lat, elev) -
				sn.SunTopocentricAzimuth(jd, dltT, lon, lat, elev))

		// Kecerahan langit latar: interpolasi Log L pada z = 90 dan z = 30
		logL1 := kastnerLogLAt(90, relAzm, sunDep)
		logL2 := kastnerLogLAt(30, relAzm, sunDep)
		logLP := ((mz-60)/30)*logL1 + ((90-mz)/30)*logL2
		ls := 290 * math.Pow(10, logLP+2.5)

		// Kecerahan Bulan di luar atmosfer
		mpa := mo.MoonTopocentricPhaseAngle(jd, dltT, lon, lat, elev)
		elTp := mo.MoonSunTopocentricElongation(jd, dltT, lon, lat, elev)
		mvisM := -12.73 + 1.49*math.Abs(kastnerRad(mpa)) + 0.043*math.Pow(kastnerRad(mpa), 4)
		sdm := mo.MoonTopocentricSemidiameter(jd, dltT, lon, lat, elev)
		// VB & workbook memakai 22/7 (bukan π); dipertahankan.
		acDeg := 0.5 * (22.0 / 7) * (sdm * sdm) * (1 + math.Cos(kastnerRad(180-elTp)))
		lMoon := (1 / acDeg) * math.Pow(2.51, 10-mvisM)

		// Massa udara
		first := math.Cos(kastnerRad(mz))
		second := 0.025 * math.Exp(-11*math.Cos(kastnerRad(mz)))
		xRaw := 1 / (first + second)
		xFinal := xRaw
		if xRaw < 0 {
			xFinal = math.NaN()
		}

		// Akhir senja
		sunDepth := -sunDep
		if twSipil == -1 && sunDepth <= -6 {
			twSipil = i
		}
		if twNaut == -1 && sunDepth <= -12 {
			twNaut = i
		}
		if twAstro == -1 && sunDepth <= -18 {
			twAstro = i
		}

		// Redaman atmosfer: k = 0,2 / 0,4 / 0,6
		lMoon2 := [3]float64{
			lMoon * math.Exp(-0.2*xFinal), lMoon * math.Exp(-0.4*xFinal), lMoon * math.Exp(-0.6*xFinal),
		}

		la1 := 290 + 105*math.Exp(-math.Pow(90-mz, 2)/1600.0)

		dm := [3]float64{math.NaN(), math.NaN(), math.NaN()}
		if inp.Mode == KastnerModeKasatMata {
			for k := range 3 {
				dm[k] = 2.5 * kastnerLog10(lMoon2[k]/(ls+la1))
			}
		} else {
			// Binokular / Teleskop (Schaefer): langit latar memakai Fp — sesuai workbook.
			sky := inp.Sky
			hil := inp.Hilal
			logT2 := (ls + la1) / (fb * sky.Ft() * sky.Fp() * sky.Fa() * sky.Fm())
			divH := fb * hil.Ft() * hil.Fp() * hil.Fa() * hil.Fr()
			for k := range 3 {
				dm[k] = 2.5 * kastnerLog10(lMoon2[k]/divH/logT2)
			}
		}

		// Deteksi penurunan setelah puncak → hentikan jika naik lagi
		for k := range 3 {
			if dm[k] < maxDm[k]-0.1 {
				turun[k] = true
			}
		}
		stop := false
		for k := range 3 {
			if turun[k] && dm[k] > maxDm[k] {
				stop = true
			}
		}
		if stop {
			break
		}

		// Simpan titik sampai ada Dm ≤ −90
		if !found90 && isFinite(dm[0]) && isFinite(dm[1]) && isFinite(dm[2]) {
			if dm[0] <= -90 || dm[1] <= -90 || dm[2] <= -90 {
				found90 = true
			} else {
				menit = append(menit, i)
				for k := range 3 {
					dmList[k] = append(dmList[k], dm[k])
				}
			}
		}

		// Jam pertama terlihat & puncak
		for k := range 3 {
			if firstMin[k] < 0 && dm[k] >= KastnerAmbangDm {
				firstMin[k] = i
			}
		}
		for k := range 3 {
			if dm[k] > maxDm[k] {
				maxDm[k] = dm[k]
				maxMin[k] = i
			}
		}

		jd += stepHari
	}

	firstStr := make([]string, 0, 3)
	maxStr := make([]string, 0, 3)
	for k := range 3 {
		if firstMin[k] >= 0 {
			firstStr = append(firstStr, kastnerHhmmss(mf, jamGrb+float64(firstMin[k])/60.0))
		} else {
			firstStr = append(firstStr, "-")
		}
	}
	for k := range 3 {
		if maxDm[k] >= 0 && maxMin[k] >= 0 {
			maxStr = append(maxStr, kastnerHhmmss(mf, jamGrb+float64(maxMin[k])/60.0))
		} else {
			maxStr = append(maxStr, "-")
		}
	}

	return KastnerResult{
		Mode:      inp.Mode,
		NamaBulan: kastnerBulanHijri[inp.BlnH-1],
		ThnH:      inp.ThnH,
		Lokasi:    k.LokasiUntukJudul(obs.Name),
		Masehi:    masehi,
		SunsetStr: kastnerHhmmss(mf, jamGrb),
		Menit:     menit,
		Dm:        dmList,
		TwSipil:   twSipil,
		TwNaut:    twNaut,
		TwAstro:   twAstro,
		FirstStr:  firstStr,
		MaxStr:    maxStr,
	}, nil
}

func kastnerHhmmss(mf MathFunction, jam float64) string {
	return mf.Dhhms(jam, "HH:MM:SS", 0, "")
}
