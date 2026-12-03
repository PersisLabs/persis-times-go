package persistimes

import (
	"strconv"
	"strings"
)

var (
	nmHrM  = [...]string{"Senin", "Selasa", "Rabu", "Kamis", "Jum'at", "Sabtu", "Ahad"}
	nmBlnM = [...]string{
		"Januari", "Februari", "Maret", "April", "Mei", "Juni",
		"Juli", "Agustus", "September", "Oktober", "November", "Desember",
	}
	nmHrH = [...]string{"Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu", "Ahad"}
	nmPsH = [...]string{"Legi", "Pahing", "Pon", "Wage", "Kliwon"}
)

// NamaBulanHijriah: nama bulan Hijriah (ejaan kanonik library), indeks 0 = Al-Muharram.
var NamaBulanHijriah = [12]string{
	"Al-Muharram", "Shafar", "Rabiul Awwal", "Rabiul Akhir", "Jumadal Ula", "Jumadal Akhirah",
	"Rajab", "Syaban", "Ramadhan", "Syawal", "Zulqadah", "Zulhijjah",
}

// JulianDay: konversi kalender Masehi/Hijriah ↔ Julian Day (port JulianDay Dart).
// Nilai nol siap dipakai: var jd persistimes.JulianDay.
type JulianDay struct {
	Mf MathFunction
}

// Kmjd: kalender Masehi → Julian Day. jamDes = jam desimal lokal, timeZone = zona waktu (jam).
// Default Dart: jamDes 0, timeZone 0.
func (JulianDay) Kmjd(tglM, blnM, thnM, jamDes, timeZone float64) float64 {
	dd := tglM + (jamDes-timeZone)/24.0
	var mm, yy float64
	if blnM > 2 {
		mm = blnM
		yy = thnM
	} else {
		mm = blnM + 12
		yy = thnM - 1
	}

	var bb float64
	if thnM+blnM/100+tglM/10000 >= 1582.1015 {
		aa := floor(yy / 100)
		bb = 2 - aa + floor(aa/4)
	} else {
		bb = 0.0
	}

	return floor(365.25*(yy+4716)) + floor(30.6001*(mm+1)) + dd + bb - 1524.5
}

// Jdkm: Julian Day → kalender Masehi.
//
// optResult: "TGLM", "BLNM", "THNM", "NMBLNM", "NMHRM", "THNMHYNS", "THNMAYNS", "JAMDES", "FRACDAY";
// default (mis. "") "Hari, tgl Bulan tahun". Default Dart: tmZn 0, optResult "".
func (JulianDay) Jdkm(jd, tmZn float64, optResult string) string {
	cjd := jd + 0.5 + tmZn/24.0
	cjdn := floor(cjd)
	fracD := cjd - cjdn

	alpha := floor((cjdn - 1867216.25) / 36524.25)
	beta := 1 + alpha - floor(alpha/4)
	gc := 0.0
	if cjdn >= 2299161 {
		gc = beta
	}

	a := cjdn + gc
	b := a + 1524
	c := floor((b - 122.1) / 365.25)
	d := floor(365.25 * c)
	e := floor((b - d) / 30.6001)

	tglM := b - d - floor(30.6001*e)
	blnM := e - 13
	if e < 14 {
		blnM = e - 1
	}
	thnM := c - 4715
	if blnM > 2 {
		thnM = c - 4716
	}

	jamDes := fracD * 24

	noHrM := cjdn - 7*floor(cjdn/7)
	nmHr := nmHrM[dartToInt(noHrM)]
	nmBln := nmBlnM[dartToInt(blnM)-1]

	tgl := jsStr(dartTrunc(tglM))
	thn := jsStr(dartTrunc(thnM))
	var thnMHYNS, thnMAYNS string
	if thnM > 0 {
		thnMHYNS = nmHr + ", " + tgl + " " + nmBln + " " + thn + " M"
		thnMAYNS = nmHr + ", " + tgl + " " + nmBln + " +" + thn
	} else {
		thnMHYNS = nmHr + ", " + tgl + " " + nmBln + " " + jsStr(dartTrunc(abs(thnM))+1) + " SM"
		thnMAYNS = nmHr + ", " + tgl + " " + nmBln + " " + thn
	}

	switch cleanOpt(optResult) {
	case "TGLM", "TGL":
		return tgl
	case "BLNM", "BLN":
		return jsStr(dartTrunc(blnM))
	case "THNM", "THN":
		return thn
	case "NMBLNM", "BULAN":
		return nmBln
	case "NMHRM", "HARI", "HR":
		return nmHr
	case "THNMHYNS":
		return thnMHYNS
	case "THNMAYNS":
		return thnMAYNS
	case "JAMDES", "JAMDESIMAL", "JAMD":
		return dartStr(jamDes)
	case "FRACDAY", "PECAHANHARI":
		return dartStr(fracD)
	default:
		return nmHr + ", " + tgl + " " + nmBln + " " + thn
	}
}

// Jde: JD + ΔT (detik). Default Dart: deltaT 0.
func (JulianDay) Jde(jd, deltaT float64) float64 {
	return jd + deltaT/86400.0
}

func (JulianDay) Jc(jd float64) float64 {
	return (jd - 2451545) / 36525
}

func (JulianDay) Jce(jde float64) float64 {
	return (jde - 2451545) / 36525
}

func (JulianDay) Jm(jc float64) float64 {
	return jc / 10.0
}

func (JulianDay) Jme(jce float64) float64 {
	return jce / 10.0
}

// epoch: 1 → Kamis 15 Juli 622 M; 2 (default) → Jumat 16 Juli 622 M.
func hijriEpoch(hCalE float64) float64 {
	if hCalE == 1 {
		return 1948439.0
	}
	return 1948440.0
}

// hijriLeapYearCorrection: koreksi tahun kabisat Hijriah (pola 1..4).
func hijriLeapYearCorrection(hCalL float64) float64 {
	switch hCalL {
	case 1:
		return 15.0
	case 3:
		return 11.0
	case 4:
		return 9.0
	}
	return 14.0
}

// Jdkh: Julian Day → kalender Hijriah (aritmetik/urfi), API paritas Dart. Untuk kode baru pakai JdKeHijriah.
//
// optResult: "" (string lengkap), "HRH"/"NHRH", "TGLH", "BLNH", "NMBLNH", "THNH". Mengembalikan int untuk
// TGLH/BLNH/THNH, selain itu string.
func (j JulianDay) Jdkh(jd, timeZone, hCalE, hCalL float64, optResult string) any {
	h := j.hijriahDariJd(jd, timeZone, hCalE, hCalL)
	switch cleanOpt(optResult) {
	case "NHRH", "HRH":
		return h.NamaHari
	case "TGLH", "TGL":
		return h.Tanggal
	case "BLNH", "BLN":
		return h.Bulan
	case "NMBLNH":
		return h.NamaBulan
	case "THNH", "THN":
		return h.Tahun
	default:
		return h.Format()
	}
}

// JdKeHijriah: Julian Day → tanggal Hijriah aritmetik (urfi), dengan epoch Jumat 16 Juli 622 M dan pola kabisat 2.
// timeZone (jam) menentukan hari lokal.
func (j JulianDay) JdKeHijriah(jd, timeZone float64) TanggalHijriah {
	return j.hijriahDariJd(jd, timeZone, 2, 2)
}

// JdKeHijriahDengan: seperti JdKeHijriah dengan epoch (hCalE: 1 = Kamis 15 Juli 622 M, 2 = Jumat 16 Juli 622 M)
// dan pola tahun kabisat (hCalL 1–4) pilihan.
func (j JulianDay) JdKeHijriahDengan(jd, timeZone float64, hCalE, hCalL int) TanggalHijriah {
	return j.hijriahDariJd(jd, timeZone, float64(hCalE), float64(hCalL))
}

func (j JulianDay) hijriahDariJd(jd, timeZone, hCalE, hCalL float64) TanggalHijriah {
	cjdn := floor(jd + 0.5 + timeZone/24)
	return j.hijriah(cjdn, hCalE, hCalL, dartToInt(j.Mf.Mod(cjdn, 7)))
}

// Khcjdn: kalender Hijriah (aritmetik) → Chronological Julian Day Number.
func (JulianDay) Khcjdn(hCalD, hCalM, hCalY, hCalE, hCalL float64) float64 {
	dltD := hijriEpoch(hCalE)
	lyCor := hijriLeapYearCorrection(hCalL)
	hCalDN := floor((10631*hCalY-10631+lyCor)/30) + floor((325*hCalM-320)/11) + (hCalD - 1)
	return dartTrunc(hCalDN + dltD)
}

// Cjdnkh: Chronological Julian Day Number → kalender Hijriah (aritmetik), API paritas Dart. Untuk kode baru pakai
// CjdnKeHijriah.
//
// optResult: "TGLH", "BLNH", "THNH" (int), "NMBLNH", "NMHRH", "PASARAN" (string). Default Dart: hCalE 2,
// hCalL 2, optResult " ".
func (j JulianDay) Cjdnkh(cjdn, hCalE, hCalL float64, optResult string) any {
	h := j.hijriahDariCjdn(cjdn, hCalE, hCalL)
	switch cleanOpt(optResult) {
	case "TGLH", "TGL":
		return h.Tanggal
	case "BLNH", "BLN":
		return h.Bulan
	case "THNH", "THN":
		return h.Tahun
	case "NMBLNH", "BULAN":
		return h.NamaBulan
	case "NMHRH", "HARI", "HR":
		return h.NamaHari
	case "NMPSM", "PASARAN", "PS":
		return h.Pasaran
	default:
		return h.NamaHari + ", " + strconv.Itoa(h.Tanggal) + ", " + h.NamaBulan + ", " + strconv.Itoa(h.Tahun)
	}
}

// CjdnKeHijriah: Chronological Julian Day Number → tanggal Hijriah aritmetik (urfi), epoch Jumat 16 Juli 622 M,
// pola kabisat 2.
func (j JulianDay) CjdnKeHijriah(cjdn float64) TanggalHijriah {
	return j.hijriahDariCjdn(cjdn, 2, 2)
}

// CjdnKeHijriahDengan: seperti CjdnKeHijriah dengan epoch (1/2) dan pola kabisat (1–4) pilihan.
func (j JulianDay) CjdnKeHijriahDengan(cjdn float64, hCalE, hCalL int) TanggalHijriah {
	return j.hijriahDariCjdn(cjdn, float64(hCalE), float64(hCalL))
}

func (j JulianDay) hijriahDariCjdn(cjdn, hCalE, hCalL float64) TanggalHijriah {
	return j.hijriah(cjdn, hCalE, hCalL, dartToInt(cjdn-7*floor(cjdn/7)))
}

// hijriah: inti Jdkh/Cjdnkh. Indeks hari dihitung pemanggil karena kedua fungsi Dart memakai rumus modulo berbeda.
func (j JulianDay) hijriah(cjdn, hCalE, hCalL float64, noHrH int) TanggalHijriah {
	dltD := hijriEpoch(hCalE)
	lyCor := hijriLeapYearCorrection(hCalL)

	hCalDN := cjdn - dltD
	x2 := floor((30*hCalDN + 29 - lyCor) / 10631)
	r2 := j.Mf.Mod(30*hCalDN+29-lyCor, 10631)
	x1 := floor((11*floor(r2/30) + 5) / 325)
	r1 := j.Mf.Mod(11*floor(r2/30)+5, 325)

	hCalD := dartToInt(floor(r1/11) + 1)
	hCalM := dartToInt(x1) + 1
	hCalY := dartToInt(x2) + 1
	noPsH := dartToInt(cjdn - 5*floor(cjdn/5))

	return TanggalHijriah{
		Tanggal:   hCalD,
		Bulan:     hCalM,
		Tahun:     hCalY,
		NamaBulan: NamaBulanHijriah[hCalM-1],
		NamaHari:  nmHrH[noHrH],
		Pasaran:   nmPsH[noPsH],
	}
}

func cleanOpt(opt string) string {
	return strings.ToUpper(strings.ReplaceAll(opt, " ", ""))
}
