// Kalender Hijriah: konversi Masehi ↔ Hijriah dengan 4 kriteria + kalender aritmetik.
package main

import (
	"fmt"
	"strconv"

	pt "github.com/PersisLabs/persis-times-go"
)

func main() {
	var cal pt.CalendarService
	var jd pt.JulianDay

	// 1) Masehi → Hijriah (tanggal sipil, Hijriah berganti saat ghurub tidak diperhitungkan di sini).
	fmt.Println("2 Desember 2026 menurut tiap kriteria:")
	fmt.Println("  MABIMS         " + cal.ServiceKalenderHijriahMABIMS(2, 12, 2026))
	fmt.Println("  Wujudul Hilal  " + cal.ServiceKalenderHijriahWH(2, 12, 2026))
	fmt.Println("  Ummul Qura     " + cal.ServiceKalenderHijriahUQ(2, 12, 2026))
	fmt.Println("  Turki / KHGT   " + cal.ServiceKalenderHijriahTURKI(2, 12, 2026))

	// 2) Hijriah → Masehi: Abq*(bulan, tahun) = JD tanggal 1 bulan Hijriah tersebut.
	fmt.Println("\nAwal bulan penting 1448 H:")
	kriteria := []struct {
		nama string
		abq  func(blnH, thnH int) float64
	}{
		{"MABIMS", cal.AbqMabims},
		{"Wujudul Hilal", cal.AbqWujudulHilal},
		{"Ummul Qura", cal.AbqUmmulQura},
		{"Turki/KHGT", cal.AbqTurki},
	}
	for _, b := range []struct {
		nama  string
		bulan int
	}{{"1 Ramadhan", 9}, {"1 Syawal", 10}, {"1 Zulhijjah", 12}} {
		fmt.Println("  " + b.nama)
		for _, k := range kriteria {
			fmt.Printf("    %-14s %s\n", k.nama, jd.Jdkm(k.abq(b.bulan, 1448), 7, ""))
		}
	}

	// 3) Julian Day & kalender aritmetik (urfi).
	jdNow := jd.Kmjd(2, 12, 2026, 19.5, 7) // 2 Des 2026 pukul 19.30 WIB
	fmt.Println("\nJD 2 Des 2026 19:30 WIB = " + strconv.FormatFloat(jdNow, 'f', -1, 64))
	fmt.Println("Kembali ke Masehi       = " + jd.Jdkm(jdNow, 7, "") + " (jam " + jd.Jdkm(jdNow, 7, "JAMDES") + ")")
	h := jd.JdKeHijriah(jdNow, 7) // TanggalHijriah{Tanggal, Bulan, Tahun, NamaBulan, NamaHari, Pasaran}
	fmt.Println("Hijriah aritmetik       = " + h.Format())
	fmt.Println("Hari pasaran            = " + h.NamaHari + " " + h.Pasaran)
}
