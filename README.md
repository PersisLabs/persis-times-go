# persis-times-go

Port Go dari library Dart [`persis_times`](https://pub.dev/packages/persis_times) **v1.0.47**, yaitu mesin hisab
aplikasi **PERSIS TIMES** (Dewan Hisab dan Rukyat PP Persatuan Islam). Backend Go (server HTTP, CLI, worker, atau
fungsi serverless) bisa memakai **rumus yang sama persis** dengan aplikasi Android/iOS Flutter-nya:

- Posisi Matahari **VSOP87D** & Bulan **ELPMPP02** (38.326 suku koreksi), juga versi **Meeus**
- **Waktu salat** (9 metode bawaan + kustom, ihtiyath, status lintang tinggi)
- **Arah kiblat** (bola, ellipsoid, Vincenty), bayangan kiblat harian, **rashdul kiblat** & antipoda Ka'bah
- **Kalender Hijriah**: MABIMS, Wujudul Hilal, Ummul Qura, Turki/KHGT, juga kalender aritmetik
- **Hisab awal bulan** & data hilal, **peta visibilitas hilal**
- **Gerhana Bulan & Matahari**: elemen Besselian, global & lokal, daftar per rentang tahun Hijriah
- Rumus tingkat aplikasi: kriteria Odeh, Yallop, Maunder, Bruin, SAAO, MABIMS, KHGT, peta zona visibilitas,
  model Kastner, jarak Vincenty, hari raya & Ramadan, fase Bulan

Tanpa dependency: cukup standard library Go. Tabel koefisien di-embed ke dalam binary.

Port bahasa lain:

- JavaScript/TypeScript [`@persislabs/persis-times`](https://github.com/PersisLabs/falak-libs/tree/main/packages/persis-times)
- PHP [`persislabs/persis-times`](https://github.com/PersisLabs/persis-times-php)
- Java/Kotlin [`io.github.persislabs:persis-times`](https://github.com/PersisLabs/persis-times-java)
- Rust [`persis-times`](https://github.com/PersisLabs/persis-times-rust)
- Dart/Flutter [`persislabs_persis_times`](https://github.com/PersisLabs/persis-times-dart) (pelengkap `persis_times`: rumus tingkat aplikasi + API bertipe)

## Instalasi

```bash
go get github.com/PersisLabs/persis-times-go
```

```go
import pt "github.com/PersisLabs/persis-times-go"
```

Butuh **Go 1.26** atau lebih baru. Dokumentasi API: [pkg.go.dev](https://pkg.go.dev/github.com/PersisLabs/persis-times-go).

## Akurasi: identik dengan versi Dart

Setiap modul diuji paritas terhadap package Dart asli memakai fixture dari
[persis-times-fixtures](https://github.com/PersisLabs/persis-times-fixtures): 16.073 kasus yang dihasilkan dengan
menjalankan `persis_times` 1.0.47 di Dart, dipakai bersama oleh semua port. Hasil Go cocok di semua area (toleransi
relatif 1e-9). CI menjalankan uji paritas dengan **Go 1.26 dan 1.27** di **amd64 dan arm64**. Contoh di bawah juga
menghasilkan output yang sama persis, baris per baris, dengan contoh di port TypeScript, PHP, dan Java.

| Area | Isi | Kasus |
|---|---|---|
| `base` | Julian Day, ΔT, format sudut & jam | 1.370 |
| `astro` | VSOP87D, ELPMPP02, nutasi | 4.454 |
| `meeus` | algoritma Meeus | 3.718 |
| `salat` | waktu salat, kalender, efemeris | 2.982 |
| `hisab` | kiblat, hisab awal bulan, peta visibilitas | 1.498 |
| `lunar` | gerhana Bulan | 517 |
| `solar` | gerhana Matahari | 511 |
| `extras` | kriteria visibilitas, Kastner, Vincenty, hari raya, fase Bulan | 1.023 |

### Opsi koreksi (opt-in)

Beberapa perilaku Dart 1.0.47 menyimpang dari rujukan ([#4](https://github.com/PersisLabs/persis-times-go/issues/4),
dari [falak-libs#21](https://github.com/PersisLabs/falak-libs/issues/21) dan
[#22](https://github.com/PersisLabs/falak-libs/issues/22)). Bawaannya dibiarkan identik dengan aplikasi PERSIS TIMES
(fixture paritas tidak berubah); koreksinya bisa dipilih:

```go
// ΔT dengan koefisien NASA yang benar + observasi IERS. Berlaku untuk seluruh paket (kalender, hisab, gerhana) dan
// global untuk proses. Memperbaiki panjang bulan tidak wajar di 1246–1276 H.
persistimes.DynamicalTimeSetModel(persistimes.DeltaTModelKoreksi)

persistimes.PrayerMethodIslamicSocietyNorthAmerica15 // ISNA −15°/−15° (entri bawaan tetap −18°/−18°)

var ak persistimes.ArahKiblat
ak.JarakQiblatSphericalRataRata(106.8456, -6.2088, persistimes.ArahKiblatRRataRataKm) // R rata-rata 6.371,0088 km

// HisabAwalBulanService.HitungDengan(..., koreksiTrue true): LongitudeTrue/LatitudeTrue Bulan bernilai geometris
// ArahKiblat.RashdulQiblatBulanDengan(tahun, tmZn, true) dan
// QiblaService.GetRashdulBulanRangeDengan(..., true): rashdul Bulan pada kulminasi atas (bawaan: bawah)
```

## Konvensi

- Satu paket `persistimes` (biasanya diimpor sebagai `pt`). Nama tipe **sama dengan versi Dart/TypeScript**
  (`SalatService`, `JulianDay`, `MathFunction`, ...), nama method sama dengan huruf pertama kapital
  (`waktuSalatHarian` → `WaktuSalatHarian`). Zero value setiap service siap dipakai: `var salat pt.SalatService`.
- Go tidak punya parameter opsional: **semua argumen ditulis**, dengan urutan sama seperti Dart. Nilai default
  Dart tertera di godoc, mis. `mf.Dhhms(x, "HH:MM:SS", 0, "")`. Parameter opsional yang boleh kosong bertipe pointer
  dan ditulis `nil`; buat pointer dengan `pt.Ptr(2)`.
- API bertipe yang lebih nyaman:
  - `pt.Ihtiyath{Subuh: 2, Magrib: 2}` (atau `pt.IhtiyathSemua(2)`) untuk
    `salat.WaktuSalatHarianIhtiyath(...)` / `salat.WaktuSalatHarianTanggal(time.Time, ...)`, menggantikan 8 argumen
    `*int`;
  - `salat.JadwalSalat(awal, akhir, ...)` → `[]SalatHarian`;
  - `hasil.AsMap()` untuk mengiterasi semua waktu salat secara berurutan;
  - `jd.JdKeHijriah(jd, tmZn)` → `TanggalHijriah` (tanggal, bulan, tahun, nama bulan, hari, pasaran).
- Model hasil berupa **struct** dengan tag `json` bernama sama dengan field Dart, jadi bisa langsung di-encode
  `encoding/json`. Enum berupa tipe string dengan `Value()` (`pt.SalatStatusBright.Value()` → `"bright"`). Metode
  salat tersedia sebagai variabel: `pt.PrayerMethodPersatuanIslam`, `PrayerMethodKemenagRI`,
  `PrayerMethodMuhammadiyah`, `PrayerMethodMuslimWorldLeague`, `PrayerMethodUmmulQura`, ..., atau
  `pt.PrayerMethodCustom(nama, hmSubuh, hmIsya)`.
- Nilai yang bisa tidak ada (`double?` di Dart) bertipe **`*float64`** dan bernilai `nil` bila tidak ada (mis. waktu
  terbenam Bulan, kontak gerhana yang tidak terjadi); nilai pasti bertipe `float64`.
- Input tidak valid dikembalikan sebagai `error`; kondisi yang membuat versi Dart crash menjadi `panic`.
- Bujur **timur positif**, lintang **utara positif**, dalam derajat desimal.
- `tmZn` = zona waktu dalam jam (WIB = 7, WITA = 8, WIT = 9).
- `elev` = ketinggian tempat (meter), `pres` = tekanan udara (mbar), `temp` = suhu (°C).
- `jd` = Julian Day (UT), `deltaT` = ΔT dalam detik (`dyn.DeltaT(jd)` dengan `var dyn pt.DynamicalTime`).
- Waktu dikembalikan sebagai **jam desimal** lokal. Format dengan `mf.Dhhm(jam, "HH:MM", 0, "")` → `"11:41"`,
  `mf.Dhhms(jam, "HH:MM:SS", 0, "")` → `"11:41:07.12"`, sudut dengan `mf.Dddms(derajat, "", nil, "")` →
  `"295° 09’ 06.258”"`.
- Untuk mencetak angka seperti Dart/JS, pakai `mf.RoundDouble(x, 2)` (= `toStringAsFixed`) atau
  `strconv.FormatFloat(x, 'f', -1, 64)`, bukan `fmt.Sprintf("%.2f")` (pembulatan berbeda).

## Cara pakai

Semua contoh di bawah dijalankan sungguhan (`examples/NN-*/main.go`). Blok **Hasil** adalah output aslinya,
diperbarui dengan `go run ./scripts/readme-examples` dan dicek di CI dengan flag `-check`.

### Waktu salat

<!-- contoh:01-waktu-salat -->
```go
// Waktu salat harian & bulanan (Jakarta, metode Persatuan Islam).
package main

import (
	"fmt"
	"time"

	pt "github.com/PersisLabs/persis-times-go"
)

func main() {
	var mf pt.MathFunction
	var salat pt.SalatService
	gLon, gLat, elev, tmZn := 106.8456, -6.2088, 8.0, 7.0
	jam := func(v pt.SalatValue) string { return mf.Dhhm(*v.Time, "HH:MM", 0, "") }

	// 1) Jadwal satu hari. Setiap waktu berupa SalatValue{Time: jam desimal | nil, Status}.
	hari := salat.WaktuSalatHarianTanggal(time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC), gLon, gLat, elev, tmZn,
		pt.PrayerMethodPersatuanIslam, pt.Ihtiyath{})
	fmt.Println("Jakarta, 2 Desember 2026 (Persatuan Islam):")
	for _, w := range hari.AsMap() {
		s := string(w.Nilai.Status)
		if w.Nilai.IsNormal() {
			s = jam(w.Nilai)
		}
		fmt.Printf("  %-9s %s\n", w.Nama, s)
	}

	// 2) Bandingkan metode: sudut Subuh/Isya berbeda.
	fmt.Println("\nSubuh & Isya per metode:")
	for _, m := range []pt.PrayerMethod{pt.PrayerMethodKemenagRI, pt.PrayerMethodMuhammadiyah,
		pt.PrayerMethodMuslimWorldLeague, pt.PrayerMethodUmmulQura} {
		r := salat.WaktuSalatHarianIhtiyath(2, 12, 2026, gLon, gLat, elev, tmZn, m, pt.Ihtiyath{}, nil)
		fmt.Printf("  %-20s subuh %s  isya %s\n", m.Name, jam(r.Subuh), jam(r.Isya))
	}

	// 3) Metode kustom + ihtiyath (menit pengaman) per waktu; waktu yang tidak diisi = 0 menit.
	kustom := salat.WaktuSalatHarianTanggal(time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC), gLon, gLat, elev, tmZn,
		pt.PrayerMethodCustom("Kustom -19/-17", -19, -17), pt.Ihtiyath{Subuh: 3, Magrib: 3})
	fmt.Printf("\nKustom -19/-17 (+3 menit): subuh %s, magrib %s\n", jam(kustom.Subuh), jam(kustom.Magrib))

	// 4) Jadwal rentang tanggal (mis. awal Ramadhan 1448 H), satu SalatHarian per hari.
	rentang := salat.JadwalSalat(time.Date(2027, 2, 8, 0, 0, 0, 0, time.UTC), time.Date(2027, 2, 12, 0, 0, 0, 0, time.UTC),
		gLon, gLat, elev, tmZn, pt.PrayerMethodPersatuanIslam, pt.Ihtiyath{})
	fmt.Println("\nTanggal      Subuh  Magrib Isya")
	for _, h := range rentang {
		fmt.Printf("  %02d-%02d-%d %s  %s  %s\n", h.Tanggal, h.Bulan, h.Tahun,
			jam(h.Waktu.Subuh), jam(h.Waktu.Magrib), jam(h.Waktu.Isya))
	}

	// 5) Lintang tinggi: status bukan "normal" ketika Matahari tidak cukup turun.
	oslo := salat.WaktuSalatHarianIhtiyath(21, 6, 2027, 10.75, 59.91, 0, 2, pt.PrayerMethodMuslimWorldLeague,
		pt.Ihtiyath{}, nil)
	fmt.Printf("\nOslo, 21 Juni 2027: subuh = %s, isya = %s\n", oslo.Subuh.Status, oslo.Isya.Status)
}
```

Hasil:

```text
Jakarta, 2 Desember 2026 (Persatuan Islam):
  subuh     04:03
  syuruk    05:27
  duha      05:42
  zuhur     11:41
  asar      15:07
  magrib    17:56
  isya      19:11
  nisfuLail 22:59

Subuh & Isya per metode:
  Kemenag RI           subuh 04:03  isya 19:11
  Muhammadiyah         subuh 04:12  isya 19:11
  Muslim World League  subuh 04:12  isya 19:06
  Ummul Qura           subuh 04:10  isya 19:26

Kustom -19/-17 (+3 menit): subuh 04:11, magrib 17:59

Tanggal      Subuh  Magrib Isya
  08-02-2027 04:35  18:17  19:28
  09-02-2027 04:36  18:17  19:28
  10-02-2027 04:36  18:17  19:28
  11-02-2027 04:36  18:16  19:28
  12-02-2027 04:37  18:16  19:27

Oslo, 21 Juni 2027: subuh = bright, isya = bright
```
<!-- /contoh -->

### Arah kiblat & rashdul kiblat

<!-- contoh:02-kiblat -->
```go
// Arah kiblat, jarak ke Ka'bah, bayangan kiblat, dan rashdul kiblat.
package main

import (
	"fmt"
	"strconv"

	pt "github.com/PersisLabs/persis-times-go"
)

func main() {
	var mf pt.MathFunction
	var jd pt.JulianDay
	dua := 2

	var qs pt.QiblaService
	q := qs.GetQibla(2, 12, 2026, 106.8456, -6.2088, 7, "spherical")
	fmt.Println("Kiblat dari Jakarta:")
	fmt.Println("  arah (bola)      " + mf.Dddms(q.ArahSpherical, "", &dua, ""))
	fmt.Println("  arah (ellipsoid) " + mf.Dddms(q.ArahEllipsoid, "", &dua, ""))
	fmt.Println("  arah (Vincenty)  " + mf.Dddms(q.ArahVincenty, "", &dua, "") + "  = " +
		mf.RoundDouble(q.ArahVincenty, 4) + "° dari utara")
	fmt.Println("  jarak (Vincenty) " + mf.RoundDouble(q.JarakVincentyKm, 1) + " km")
	bayangan := "-"
	if q.Bayangan1 != nil {
		bayangan = mf.Dhhms(*q.Bayangan1, "HH:MM:SS", 0, "")
	}
	fmt.Println("  bayangan kiblat 2 Des 2026: " + bayangan + " WIB")

	// Rashdul kiblat: Matahari tepat di atas Ka'bah (bayangan benda tegak mengarah kiblat).
	// Jdkm(..., "JAMDES") mengembalikan string, jadi diurai dulu dengan strconv.ParseFloat.
	waktu := func(e pt.QiblaEventResult) string {
		j, _ := strconv.ParseFloat(jd.Jdkm(e.Jd, 7, "JAMDES"), 64)
		return jd.Jdkm(e.Jd, 7, "") + " pukul " + mf.Dhhms(j, "HH:MM:SS", 0, "") + " WIB"
	}
	fmt.Println("\nRashdul kiblat 2026 (tahun dari thnM):")
	fmt.Println("  " + waktu(q.Rashdul1))
	fmt.Println("  " + waktu(q.Rashdul2))

	// Kota lain, langsung lewat ArahKiblat.
	var ak pt.ArahKiblat
	fmt.Println("\nArah kiblat (Vincenty) & jarak:")
	for _, k := range []struct {
		nama     string
		lon, lat float64
	}{{"London", -0.1276, 51.5072}, {"New York", -74.006, 40.7128}, {"Tokyo", 139.6917, 35.6895}} {
		arah := ak.ArahQiblaVincenty(k.lon, k.lat, "PtoQ")
		jarak := ak.ArahQiblaVincenty(k.lon, k.lat, "Dist") / 1000
		fmt.Printf("  %-9s %6s°  %s km\n", k.nama, mf.RoundDouble(arah, 2), mf.RoundDouble(jarak, 0))
	}
}
```

Hasil:

```text
Kiblat dari Jakarta:
  arah (bola)      295° 09’ 06.26”
  arah (ellipsoid) 295° 00’ 20.56”
  arah (Vincenty)  295° 01’ 28.85”  = 295.0247° dari utara
  jarak (Vincenty) 7922.2 km
  bayangan kiblat 2 Des 2026: 08:49:02 WIB

Rashdul kiblat 2026 (tahun dari thnM):
  Kamis, 28 Mei 2026 pukul 16:17:58 WIB
  Rabu, 15 Juli 2026 pukul 16:26:42 WIB

Arah kiblat (Vincenty) & jarak:
  London    118.87°  4795 km
  New York   58.40°  10324 km
  Tokyo     293.09°  9491 km
```
<!-- /contoh -->

### Kalender Hijriah

<!-- contoh:03-kalender-hijriah -->
```go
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
```

Hasil:

```text
2 Desember 2026 menurut tiap kriteria:
  MABIMS         Rabu, 2 Desember 2026 M | 22 Jumadal Akhirah 1448 H
  Wujudul Hilal  Rabu, 2 Desember 2026 M | 22 Jumadal Akhirah 1448 H
  Ummul Qura     Rabu, 2 Desember 2026 M | 22 Jumadal Akhirah 1448 H
  Turki / KHGT   Rabu, 2 Desember 2026 M | 23 Jumadal Akhirah 1448 H

Awal bulan penting 1448 H:
  1 Ramadhan
    MABIMS         Senin, 8 Februari 2027
    Wujudul Hilal  Senin, 8 Februari 2027
    Ummul Qura     Senin, 8 Februari 2027
    Turki/KHGT     Senin, 8 Februari 2027
  1 Syawal
    MABIMS         Rabu, 10 Maret 2027
    Wujudul Hilal  Rabu, 10 Maret 2027
    Ummul Qura     Selasa, 9 Maret 2027
    Turki/KHGT     Selasa, 9 Maret 2027
  1 Zulhijjah
    MABIMS         Sabtu, 8 Mei 2027
    Wujudul Hilal  Sabtu, 8 Mei 2027
    Ummul Qura     Jum'at, 7 Mei 2027
    Turki/KHGT     Jum'at, 7 Mei 2027

JD 2 Des 2026 19:30 WIB = 2461377.0208333335
Kembali ke Masehi       = Rabu, 2 Desember 2026 (jam 19.5)
Hijriah aritmetik       = Rabu, 21 Jumadal Akhirah 1448
Hari pasaran            = Rabu Pon
```
<!-- /contoh -->

### Hisab awal bulan (data hilal)

<!-- contoh:04-hisab-awal-bulan -->
```go
// Hisab awal bulan: ijtimak, ghurub, data hilal, dan status kriteria (awal Ramadhan 1448 H, Jakarta).
package main

import (
	"fmt"
	"strconv"

	pt "github.com/PersisLabs/persis-times-go"
)

func main() {
	var mf pt.MathFunction
	var jd pt.JulianDay
	nol := 0
	tmZn := 7.0
	waktu := func(x float64) string {
		j, _ := strconv.ParseFloat(jd.Jdkm(x, tmZn, "JAMDES"), 64)
		return jd.Jdkm(x, tmZn, "") + " " + mf.Dhhms(j, "HH:MM:SS", 0, "") + " WIB"
	}
	status := func(s float64) string {
		if s == 1 {
			return "memenuhi"
		}
		return "tidak memenuhi"
	}

	for _, tbhHari := range []int{0, 1} {
		var svc pt.HisabAwalBulanService
		h := svc.Hitung(
			9, 1448, // bulan & tahun Hijriah yang dicari awalnya
			106.8456, -6.2088, // gLon, gLat
			tmZn, 8, // tmZn, elev
			1010, 27, // pres (mbar), temp (°C)
			tbhHari, // 0 = ghurub hari ijtimak, 1 = sehari sesudahnya
			1)       // optKriteria

		terbenam := "-"
		if h.MoonsetJD != nil {
			terbenam = waktu(*h.MoonsetJD)
		}
		fmt.Printf("Hilal awal Ramadhan 1448 H, Jakarta (tbhHari = %d)\n", tbhHari)
		fmt.Println("  Ijtimak (geosentris)   " + waktu(h.GeojdIjtimak))
		fmt.Println("  Ghurub Matahari        " + waktu(h.SunsetJD))
		fmt.Println("  Terbenam Bulan         " + terbenam)
		fmt.Println("  Umur hilal             " + mf.Dhhm((h.SunsetJD-h.GeojdIjtimak)*24, "HHMM", 0, ""))
		fmt.Println("  Tinggi hilal hakiki    " + mf.Dddms(h.MoonTopo.AltitudeAirlessCenter, "", &nol, "") +
			" (toposentris, pusat piringan)")
		fmt.Println("  Tinggi hilal mar'i     " + mf.Dddms(h.MoonTopo.AltitudeObservedUpper, "", &nol, "") +
			" (+refraksi, piringan atas)")
		fmt.Println("  Elongasi (geo / topo)  " + mf.RoundDouble(h.Hilal.ElongationGeo, 2) + "° / " +
			mf.RoundDouble(h.Hilal.ElongationTopo, 2) + "°")
		fmt.Println("  q Odeh                 " + mf.RoundDouble(h.Hilal.QOdeh, 3))
		fmt.Println("  Kriteria MABIMS        " + status(h.ImkanMabimsStatus))
		fmt.Println("  Kriteria Turki/KHGT    " + status(h.ImkanTurkiStatus))
		fmt.Println("  Wujudul hilal          " + status(h.WujudHilalStatus) + "\n")
	}
}
```

Hasil:

```text
Hilal awal Ramadhan 1448 H, Jakarta (tbhHari = 0)
  Ijtimak (geosentris)   Sabtu, 6 Februari 2027 22:56:04 WIB
  Ghurub Matahari        Sabtu, 6 Februari 2027 18:17:31 WIB
  Terbenam Bulan         Sabtu, 6 Februari 2027 18:06:00 WIB
  Umur hilal             -04h 39m
  Tinggi hilal hakiki    -3° 34’ 28” (toposentris, pusat piringan)
  Tinggi hilal mar'i     -2° 52’ 14” (+refraksi, piringan atas)
  Elongasi (geo / topo)  2.18° / 2.95°
  q Odeh                 -9.678
  Kriteria MABIMS        tidak memenuhi
  Kriteria Turki/KHGT    tidak memenuhi
  Wujudul hilal          tidak memenuhi

Hilal awal Ramadhan 1448 H, Jakarta (tbhHari = 1)
  Ijtimak (geosentris)   Sabtu, 6 Februari 2027 22:56:04 WIB
  Ghurub Matahari        Ahad, 7 Februari 2027 18:17:25 WIB
  Terbenam Bulan         Ahad, 7 Februari 2027 18:46:33 WIB
  Umur hilal             19h 21m
  Tinggi hilal hakiki    5° 59’ 02” (toposentris, pusat piringan)
  Tinggi hilal mar'i     6° 26’ 36” (+refraksi, piringan atas)
  Elongasi (geo / topo)  8.93° / 8.15°
  q Odeh                 0.694
  Kriteria MABIMS        memenuhi
  Kriteria Turki/KHGT    memenuhi
  Wujudul hilal          memenuhi
```
<!-- /contoh -->

### Gerhana

<!-- contoh:05-gerhana -->
```go
// Gerhana Matahari (global & lokal) dan daftar gerhana Bulan/Matahari per rentang tahun Hijriah.
package main

import (
	"fmt"
	"strconv"

	pt "github.com/PersisLabs/persis-times-go"
)

func main() {
	var mf pt.MathFunction
	var jd pt.JulianDay
	nol := 0
	jam := func(x *float64, tz float64) string {
		if x == nil {
			return "-"
		}
		j, _ := strconv.ParseFloat(jd.Jdkm(*x, tz, "JAMDES"), 64)
		return mf.Dhhms(j, "HH:MM:SS", 0, "")
	}

	// 1) Gerhana Matahari global. blnH/thnH = bulan Hijriah tempat gerhana terjadi (akhir bulan).
	var solar pt.SolarEclipseService
	g := solar.SolarEclipseGlobal(9, 1445)
	fmt.Println("Gerhana Matahari Ramadhan 1445 H (global):")
	fmt.Println("  jenis       " + g.Jenis)
	fmt.Println("  puncak      " + jd.Jdkm(*g.MxUT, 0, "") + " " + jam(g.MxUT, 0) + " UT")
	fmt.Println("  di          " + mf.Dddms(*g.LatMx, "", &nol, "LAT") + ", " + mf.Dddms(*g.LonMx, "", &nol, "LON"))
	fmt.Println("  magnitudo   " + mf.RoundDouble(*g.Magnitude, 4))
	fmt.Println("  totalitas   " + mf.Dhhms(*g.DurasiTotalitas, "MMSS", 0, "") + " (di titik puncak)")
	fmt.Println("  lebar jalur " + mf.RoundDouble(*g.Lebar, 0) + " km")

	// 2) Gerhana Matahari lokal: 20 April 2023 dilihat dari Jakarta.
	//    Argumen: blnH, thnH, gLon, gLat, elev, pres, temp, tmZn.
	lokal := solar.SolarEclipseLocal(9, 1444, 106.8456, -6.2088, 8, 1010, 27, 7)
	fmt.Println("\nGerhana Matahari 20 April 2023 dari Jakarta:")
	fmt.Println("  jenis       " + lokal.Jenis)
	fmt.Println("  mulai       " + jam(lokal.U1UT, 7) + " WIB")
	fmt.Println("  puncak      " + jam(lokal.MxUT, 7) + " WIB (tinggi Matahari " + mf.RoundDouble(*lokal.AltMx, 1) + "°)")
	fmt.Println("  selesai     " + jam(lokal.U4UT, 7) + " WIB")
	fmt.Println("  magnitudo   " + mf.RoundDouble(*lokal.Magnitude, 3) + ", tertutup " +
		mf.RoundDouble(*lokal.Obscuration, 1) + "%")

	// 3) Daftar gerhana Bulan 1447–1448 H (waktu dalam UT; tampilkan dalam WIB).
	fmt.Println("\nGerhana Bulan 1447–1448 H (WIB):")
	var lunar pt.LunarEclipseService
	for _, e := range lunar.LunarEclipseGlobalRangeHijri(1447, 1448) {
		total := ""
		if e.DurasiTotal != nil && *e.DurasiTotal != 0 {
			total = ", total " + mf.Dhhm(*e.DurasiTotal, "HHMM", 0, "")
		}
		fmt.Printf("  %-26s puncak %s  %s%s\n", jd.Jdkm(*e.Mx, 7, ""), jam(e.Mx, 7), e.Jenis, total)
	}

	// 4) Daftar gerhana Matahari global 1447–1450 H.
	fmt.Println("\nGerhana Matahari 1447–1450 H:")
	for _, e := range solar.SolarEclipseGlobalRangeHijri(1447, 1450, pt.TimeScaleJdUT) {
		fmt.Printf("  %-26s %s\n", jd.Jdkm(*e.MxUT, 0, ""), e.Jenis)
	}
}
```

Hasil:

```text
Gerhana Matahari Ramadhan 1445 H (global):
  jenis       Sentral Total
  puncak      Senin, 8 April 2024 18:17:18 UT
  di          25° 17’ 24”N, 104° 08’ 21”W
  magnitudo   1.0566
  totalitas   04m 29s (di titik puncak)
  lebar jalur 198 km

Gerhana Matahari 20 April 2023 dari Jakarta:
  jenis       GERHANA MATAHARI SEBAGIAN
  mulai       09:29:22 WIB
  puncak      10:45:18 WIB (tinggi Matahari 65.9°)
  selesai     12:06:37 WIB
  magnitudo   0.498, tertutup 39.0%

Gerhana Bulan 1447–1448 H (WIB):
  Senin, 8 September 2025    puncak 01:11:46  GERHANA BULAN TOTAL, total 01h 22m
  Selasa, 3 Maret 2026       puncak 18:33:40  GERHANA BULAN TOTAL, total 00h 58m
  Jum'at, 28 Agustus 2026    puncak 11:12:52  GERHANA BULAN SEBAGIAN
  Ahad, 21 Februari 2027     puncak 06:12:52  GERHANA BULAN PENUMBRAL

Gerhana Matahari 1447–1450 H:
  Ahad, 21 September 2025    Non Sentral Sebagian
  Selasa, 17 Februari 2026   Sentral Cincin
  Rabu, 12 Agustus 2026      Sentral Total
  Sabtu, 6 Februari 2027     Sentral Cincin
  Senin, 2 Agustus 2027      Sentral Total
  Rabu, 26 Januari 2028      Sentral Cincin
  Sabtu, 22 Juli 2028        Sentral Total
  Ahad, 14 Januari 2029      Non Sentral Sebagian
```
<!-- /contoh -->

### Posisi Matahari & Bulan, format sudut

<!-- contoh:06-posisi-matahari-bulan -->
```go
// Posisi Matahari & Bulan: ringkasan efemeris, fungsi tingkat rendah, Meeus, dan format sudut/jam.
package main

import (
	"fmt"
	"strconv"

	pt "github.com/PersisLabs/persis-times-go"
)

func main() {
	var mf pt.MathFunction
	var jdc pt.JulianDay
	satu := 1
	gLon, gLat, elev := 106.8456, -6.2088, 8.0

	// 1) Ringkasan efemeris siap pakai (geosentris & toposentris).
	//    Argumen: tglM, blnM, thnM, jam, menit, detik (06:00 WIB), gLon, gLat, elev, tmZn, temp, pres, deltaT (nil = otomatis).
	var ss pt.SunService
	var ms pt.MoonService
	sun := ss.Calculate(2, 12, 2026, 6, 0, 0, gLon, gLat, elev, 7, 27, 1010, nil)
	moon := ms.Calculate(2, 12, 2026, 6, 0, 0, gLon, gLat, elev, 7, 27, 1010, nil)
	fmt.Println("2 Des 2026 06:00 WIB, Jakarta (JD " + strconv.FormatFloat(sun.Jd, 'f', -1, 64) + ", ΔT " +
		mf.RoundDouble(sun.DeltaT, 2) + " s)")
	fmt.Println("  Matahari: deklinasi " + mf.Dddms(sun.GeoDeclinationApparent, "", &satu, "") + ", jarak " +
		mf.RoundDouble(sun.GeoDistanceAu, 6) + " AU")
	fmt.Println("  Bulan   : RA " + mf.Dhhms(moon.GeoRightAscensionApparent/15, "HH:MM:SS", 1, "") +
		", deklinasi " + mf.Dddms(moon.GeoDeclinationApparent, "", &satu, ""))
	fmt.Println("            jarak " + mf.RoundDouble(moon.GeoDistanceKm, 0) + " km, iluminasi " +
		mf.RoundDouble(moon.GeoIlluminatedFraction, 1) + "%")
	fmt.Println("            tinggi " + mf.RoundDouble(moon.TopoAltitudeCenterObserved, 2) + "°, azimut " +
		mf.RoundDouble(moon.TopoAzimuthApparent, 2) + "°")
	jamLokal := func(x *float64) string {
		if x == nil || *x == 0 {
			return "-"
		}
		j, _ := strconv.ParseFloat(jdc.Jdkm(*x, 7, "JAMDES"), 64)
		return mf.Dhhm(j, "HH:MM", 0, "")
	}
	fmt.Println("            terbit " + jamLokal(moon.JdMoonRise) + ", transit " + jamLokal(moon.JdMoonTransit) +
		", terbenam " + jamLokal(moon.JdMoonSet) + " WIB")

	// 2) Fungsi tingkat rendah: argumen (jd UT, deltaT, bujur, lintang, elevasi, ...).
	jd := jdc.Kmjd(2, 12, 2026, 6.0, 7)
	var dyn pt.DynamicalTime
	dT := dyn.DeltaT(jd)
	var sf pt.SunFunction
	var mo pt.MoonFunction
	fmt.Println("\nFungsi tingkat rendah:")
	fmt.Println("  bujur ekliptika Matahari (apparent) " + mf.RoundDouble(sf.SunGeocentricLongitude(jd, dT, "Appa"), 6) + "°")
	fmt.Println("  equation of time                   " + mf.Dhhms(sf.EquationOfTime(jd, dT), "MMSS", 1, "+-"))
	fmt.Println("  tinggi Bulan toposentris (htc)     " +
		mf.RoundDouble(mo.MoonTopocentricAltitude(jd, dT, gLon, gLat, elev, 1010, 27, "htc"), 4) + "°")
	fmt.Println("  elongasi Bulan–Matahari (geo)      " + mf.RoundDouble(mo.MoonSunGeocentricElongation(jd, dT), 4) + "°")

	// 3) Algoritma Meeus (lebih ringan, presisi sedikit di bawah VSOP87/ELP).
	var sc pt.SunCalculator
	fmt.Println("  deklinasi Matahari Meeus vs VSOP   " + mf.RoundDouble(sc.SunGeocentricDeclination(jd, dT), 6) +
		"° vs " + mf.RoundDouble(sf.SunGeocentricDeclination(jd, dT), 6) + "°")

	// 4) Format sudut & jam (Go tidak punya overload: semua parameter ditulis, nilai default Dart tertera di godoc).
	dua := 2
	fmt.Println("\nFormat:")
	fmt.Println("  dddms(-6.2088, LINTANG)  " + mf.Dddms(-6.2088, "", &dua, "L"))
	fmt.Println("  dddms(106.8456, BUJUR)   " + mf.Dddms(106.8456, "", &dua, "B"))
	fmt.Println("  dhhms(17.9333)           " + mf.Dhhms(17.9333, "HH:MM:SS", 2, ""))
	fmt.Println("  dhhm(17.9333)            " + mf.Dhhm(17.9333, "HH:MM", 0, ""))
}
```

Hasil:

```text
2 Des 2026 06:00 WIB, Jakarta (JD 2461376.4583333335, ΔT 72.48 s)
  Matahari: deklinasi -21° 54’ 47.1”, jarak 0.986039 AU
  Bulan   : RA 11:14:15.6, deklinasi 2° 37’ 24.4”
            jarak 381275 km, iluminasi 42.6%
            tinggi 79.29°, azimut 33.90°
            terbit 00:15, transit 06:24, terbenam 12:35 WIB

Fungsi tingkat rendah:
  bujur ekliptika Matahari (apparent) 249.763035°
  equation of time                   +10m 49.4s
  tinggi Bulan toposentris (htc)     79.2012°
  elongasi Bulan–Matahari (geo)      81.3087°
  deklinasi Matahari Meeus vs VSOP   -21.912953° vs -21.913073°

Format:
  dddms(-6.2088, LINTANG)  6° 12’ 31.68” LS
  dddms(106.8456, BUJUR)   106° 50’ 44.16” BT
  dhhms(17.9333)           17:55:59.88
  dhhm(17.9333)            17:56
```
<!-- /contoh -->

### Rumus tingkat aplikasi (visibilitas, Kastner, hari raya, fase Bulan)

<!-- contoh:07-extras -->
```go
// Rumus tingkat aplikasi: kriteria visibilitas, peta zona, Kastner, Vincenty, hari raya, dan fase Bulan.
package main

import (
	"fmt"
	"log"
	"slices"

	pt "github.com/PersisLabs/persis-times-go"
)

func main() {
	var mf pt.MathFunction
	f := mf.RoundDouble // = toStringAsFixed Dart
	ya := func(x float64) string {
		if x >= 0 {
			return "ya"
		}
		return "tidak"
	}
	ve := pt.VisibilityEngine

	// 1) Kriteria visibilitas hilal di satu titik (ghurub 7 Feb 2027, Jakarta).
	// "Akurasi Sedang" = Meeus; "Akurasi Tinggi" = VSOP87D/ELPMPP02.
	astro := ve.AstroUntukAkurasi("Akurasi Sedang")
	ijt := ve.PreHitungIjtimak(9, 1448) // ijtimak menjelang Ramadhan 1448 H
	v := ve.SunsetValues(7, 2, 2027, -6.2088, 106.8456, ijt.JdIjtimak, astro.Sn, astro.Mo)
	fmt.Println("Visibilitas hilal, ghurub 7 Feb 2027, Jakarta:")
	fmt.Println("  tinggi topo " + f(v.MoonAltTopo, 2) + "°, mar'i " + f(v.MoonAltMari, 2) + "°, ARCV " +
		f(v.Arcv, 2) + "°, DAZ " + f(v.Daz, 2) + "°, W " + f(v.W, 3) + "'")
	fmt.Println("  Odeh   q = " + f(ve.QOdeh(v.Arcv, v.W), 3) + "   (≥ 5.65 mata telanjang, ≥ 2.00 alat bantu optik)")
	fmt.Println("  Yallop q = " + f(ve.QYallop(v.ArcvGeo, v.WYallop), 3) + "   (> 0.216 mudah terlihat)")
	maunder := ve.Maunder(v.Arcv, v.Daz)
	fmt.Println("  Maunder  = " + f(maunder, 3) + "   terpenuhi: " + ya(maunder))
	bruin := ve.Bruin(v.Arcv, v.W)
	fmt.Println("  Bruin    = " + f(bruin, 3) + "   terpenuhi: " + ya(bruin))
	s := ve.Saao(v.MoonAltTopo, v.Daz)
	fmt.Println("  SAAO     = optik " + f(s.V1, 3) + ", mata " + f(s.V2, 3))
	mabims := ve.KriteriaMabims(v.MoonAltMari, v.EloGeo)
	fmt.Println("  MABIMS   = " + f(mabims, 3) + "   terpenuhi: " + ya(mabims))
	turki := ve.KriteriaTurki(v.MoonAltGeo, v.EloGeo)
	fmt.Println("  Turki    = " + f(turki, 3) + "   terpenuhi: " + ya(turki))

	// 2) Peta zona visibilitas global (poligon [lat, lon] siap digambar di Leaflet/Mapbox/Google Maps).
	// LatStep, Method, SubuhAngle, Akurasi bertipe pointer: nil = default.
	peta := ve.ComputeVisibility(pt.VisibilityComputeParams{BlnH: 9, ThnH: 1448, TbhHari: 1,
		LatStep: pt.Ptr(5.0), Method: pt.Ptr("Odeh")})
	fmt.Printf("\nPeta Odeh 1 Ramadhan 1448 H (ghurub %d-%d-%d):\n", peta.Info.TglM, peta.Info.BlnM, peta.Info.ThnM)
	zona := []string{"A: mata telanjang", "B: alat optik, bisa mata", "C: alat optik saja", "merah: tidak mungkin"}
	for i, z := range zona {
		fmt.Printf("  zona %-26s poligon %d titik\n", z, len(peta.Polygons[i]))
	}
	garis := 0
	for _, l := range peta.AltitudeLines {
		if len(l) > 0 {
			garis++
		}
	}
	fmt.Printf("  garis ketinggian 0°–5°: %d garis\n", garis)

	// 3) Model Kastner: kecerahan hilal relatif terhadap langit senja (Dm ≥ 1 = berpeluang terlihat).
	obs := pt.KastnerObserver{Name: "INDONESIA Jakarta", Lat: -6.2088, Lon: 106.8456, Elev: 8, Tz: 7, Temp: 10, Pres: 1010}
	k, err := pt.Kastner.HitungKastner(pt.KastnerInput{BlnH: 9, ThnH: 1448, TambahHari: 1, JumlahMenit: 40,
		Mode: pt.KastnerModeKasatMata, Obs: obs, Sky: pt.NewKastnerOptics(), Hilal: pt.NewKastnerOptics()})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("\nKastner %s %d H, %s, %s, ghurub %s:\n", k.NamaBulan, k.ThnH, k.Lokasi, k.Masehi, k.SunsetStr)
	for i, langit := range []string{"bersih (k=0.2)", "moderat (k=0.4)", "kotor (k=0.6)"} {
		fmt.Printf("  langit %-16s Dm maks %s, pertama terlihat %s\n", langit, f(slices.Max(k.Dm[i]), 2), k.FirstStr[i])
	}

	// 4) Jarak geodesik Vincenty (WGS84).
	d := pt.Vincenty.VincentyDistance(-6.2088, 106.8456, -6.9175, 107.6191) // Jakarta → Bandung
	fmt.Println("\nJakarta → Bandung: " + f(d.JarakKm, 2) + " km, azimut " + f(d.AzimutAwal, 2) + "°")

	// 5) Hari raya berikutnya & malam Ramadhan (kalender "mabims" | "turki" | "ummulqura").
	for _, key := range []string{"mabims", "turki"} {
		h := pt.HariRaya.HariRayaBerikutnya(key, pt.TanggalSipil{Tahun: 2026, Bulan: 12, Tanggal: 2})
		fmt.Printf("Hari raya (%-6s): 1 Ramadhan %s, Idulfitri %s, Iduladha %s\n", key,
			h.Ramadan.Iso[:10], h.Fitri.Iso[:10], h.Adha.Iso[:10])
	}
	var rh pt.RamadanHelper
	fmt.Printf("Malam 7 Feb 2027 sudah Ramadhan? %t; malam 6 Feb? %t\n",
		rh.IsRamadanMalam(7, 2, 2027, "mabims"), rh.IsRamadanMalam(6, 2, 2027, "mabims"))

	// 6) Fase Bulan setahun (waktu lokal).
	fmt.Println("\nFase Bulan Januari–Februari 2027 (WIB):")
	nama := pt.NamaFaseBulan()
	for _, e := range pt.FaseBulan.FaseBulanSetahun(2027, 7) {
		if e.Bulan <= 2 {
			fmt.Printf("  %02d-%02d-%d %s  %s\n", e.Tanggal, e.Bulan, e.Tahun, mf.Dhhm(e.Hour, "HH:MM", 0, ""), nama[e.Kind])
		}
	}
}
```

Hasil:

```text
Visibilitas hilal, ghurub 7 Feb 2027, Jakarta:
  tinggi topo 6.07°, mar'i 6.21°, ARCV 6.91°, DAZ 4.30°, W 0.150'
  Odeh   q = 0.682   (≥ 5.65 mata telanjang, ≥ 2.00 alat bantu optik)
  Yallop q = -0.290   (> 0.216 mudah terlihat)
  Maunder  = -3.424   terpenuhi: tidak
  Bruin    = -4.150   terpenuhi: tidak
  SAAO     = optik 0.202, mata -1.695
  MABIMS   = 2.518   terpenuhi: ya
  Turki    = 0.918   terpenuhi: ya

Peta Odeh 1 Ramadhan 1448 H (ghurub 7-2-2027):
  zona A: mata telanjang          poligon 237 titik
  zona B: alat optik, bisa mata   poligon 237 titik
  zona C: alat optik saja         poligon 237 titik
  zona merah: tidak mungkin       poligon 237 titik
  garis ketinggian 0°–5°: 5 garis

Kastner Ramadhan 1448 H, JAKARTA, INDONESIA, Ahad, 7 Februari 2027 M, ghurub 18:17:25:
  langit bersih (k=0.2)   Dm maks 0.64, pertama terlihat -
  langit moderat (k=0.4)  Dm maks -2.95, pertama terlihat -
  langit kotor (k=0.6)    Dm maks -5.85, pertama terlihat -

Jakarta → Bandung: 116.02 km, azimut 132.54°
Hari raya (mabims): 1 Ramadhan 2027-02-08, Idulfitri 2027-03-10, Iduladha 2027-05-17
Hari raya (turki ): 1 Ramadhan 2027-02-08, Idulfitri 2027-03-09, Iduladha 2027-05-16
Malam 7 Feb 2027 sudah Ramadhan? true; malam 6 Feb? false

Fase Bulan Januari–Februari 2027 (WIB):
  08-01-2027 03:24  Bulan Baru (New Moon)
  16-01-2027 03:34  Kuartir Pertama
  22-01-2027 19:17  Bulan Purnama (Full Moon)
  29-01-2027 17:56  Kuartir Akhir
  06-02-2027 22:56  Bulan Baru (New Moon)
  14-02-2027 14:58  Kuartir Pertama
  21-02-2027 06:24  Bulan Purnama (Full Moon)
  28-02-2027 12:16  Kuartir Akhir
```
<!-- /contoh -->

## Performa

- Tabel VSOP87D/ELPMPP02 (±1,9 MB) di-embed ke dalam binary dengan `go:embed` dan diurai saat pertama dipakai,
  **sekali per proses** (`sync.OnceValue`). Pemanggilan berikutnya memakai tabel yang sama di memori.
- Pemuatan tabel aman dipakai dari banyak goroutine. Beberapa tipe menyimpan cache di field-nya (mis.
  `CalendarService`), sehingga satu nilai **tidak** aman dipakai bersamaan oleh beberapa goroutine; buat satu nilai
  per goroutine (zero value-nya murah).
- Fungsi yang mencari awal bulan Hijriah (`CalendarService.ServiceKalenderHijriah*`, `Abq*`) melakukan banyak hisab
  sekaligus. Simpan hasilnya (cache) bila dipanggil berulang.

## Pengembangan

```bash
go run ./scripts/fetch-fixtures            # unduh fixture paritas ke testdata/fixtures (versi + sha256 dipin)
go test ./...                              # uji paritas penuh (±2 menit)
go run ./scripts/readme-examples           # jalankan examples/ & perbarui blok "Hasil" di README
go run ./scripts/readme-examples -check    # gagal bila README tidak sinkron (dipakai CI)
```

Panduan port & semantik angka Dart vs Go (termasuk FMA di arm64) ada di [PORTING.md](PORTING.md). Kejanggalan di
kode Dart sengaja **dipertahankan** demi paritas, dan ditandai `// CATATAN:` di sumber. Untuk menguji dengan fixture
lokal, set `PERSIS_TIMES_FIXTURES=<folder>`.

## Lisensi

MIT. Lihat [LICENSE](LICENSE). Rumus dan data berasal dari package Dart `persis_times` (Abu Sabda: Dewan Hisab dan
Rukyat PP PERSIS).
