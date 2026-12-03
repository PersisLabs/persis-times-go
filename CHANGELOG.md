# Changelog

Semua perubahan penting pada `github.com/PersisLabs/persis-times-go` dicatat di sini.
Format mengikuti [Keep a Changelog](https://keepachangelog.com/id-ID/1.1.0/), versi mengikuti [SemVer](https://semver.org/lang/id/).

## [Unreleased]

## [0.1.0] - 2026-12-03

Rilis pertama. Port Go 1:1 dari library Dart [`persis_times`](https://pub.dev/packages/persis_times)
v1.0.47, mesin hisab aplikasi PERSIS TIMES (Dewan Hisab dan Rukyat PP Persatuan Islam), lewat port TypeScript, PHP,
dan Java.

### Ditambahkan

- **Posisi benda langit**: Matahari VSOP87D dan Bulan ELPMPP02 (38.326 suku), nutasi & obliquity, ΔT, juga versi
  Meeus (`SunCalculator`, `MoonCalculator`, `NutationCalculator`). `SunService` dan `MoonService` untuk ringkasan
  efemeris.
- **Waktu salat** (`SalatService`): 9 metode bawaan + `PrayerMethodCustom()`, ihtiyath per waktu, jadwal harian dan
  rentang tanggal, status lintang tinggi. API bertipe `Ihtiyath`, `WaktuSalatHarianTanggal(time.Time, ...)`,
  `JadwalSalat(...) []SalatHarian`, dan `SalatDailyResult.AsMap()`.
- **Kiblat** (`QiblaService`, `ArahKiblat`): arah bola, ellipsoid, dan Vincenty, jarak, bayangan kiblat harian,
  rashdul kiblat dan antipoda Ka'bah.
- **Kalender Hijriah** (`CalendarService`): kriteria MABIMS, Wujudul Hilal, Ummul Qura, dan Turki/KHGT, konversi dua
  arah, kalender aritmetik (`JulianDay.JdKeHijriah` → `TanggalHijriah`), hari pasaran.
- **Hisab awal bulan** (`HisabAwalBulanService`): ijtimak, ghurub, data hilal toposentris/geosentris, status kriteria;
  **peta visibilitas hilal** (`PetaVisibilitasService`).
- **Gerhana** (`LunarEclipseService`, `SolarEclipseService`): elemen Besselian, gerhana global dan lokal, daftar
  gerhana per rentang tahun Hijriah.
- **Rumus tingkat aplikasi**: kriteria Odeh, Yallop, Maunder, Bruin, SAAO, MABIMS, Turki/KHGT, peta zona visibilitas,
  model Kastner, jarak Vincenty, hari raya & `RamadanHelper`, fase Bulan setahun.
- Tanpa dependency di luar standard library. Tabel koefisien VSOP87D/ELPMPP02 di-embed (`go:embed`) dalam format biner
  ringkas, dimuat malas sekali per proses dan aman lintas goroutine.
- Model hasil berupa struct dengan tag `json` bernama sama dengan field Dart; nilai yang bisa tidak ada bertipe
  pointer (`*float64`).
- README dengan 7 contoh siap jalan beserta output aslinya (identik dengan versi TypeScript, PHP, dan Java); contoh ini
  ikut dijalankan dan dicocokkan di CI (`go run ./scripts/readme-examples -check`).

### Akurasi

Diuji paritas terhadap package Dart asli dengan 16.073 kasus dari
[persis-times-fixtures](https://github.com/PersisLabs/persis-times-fixtures) v1.0.47 (base, astro, meeus, salat,
hisab, gerhana Bulan, gerhana Matahari, extras); hasilnya identik dalam toleransi relatif 1e-9. CI menjalankan uji
paritas dengan Go 1.26 dan 1.27 di amd64 dan arm64. Di arm64 compiler Go bisa menggabungkan `x*y+z` menjadi FMA;
titik yang memengaruhi hasil sudah dipaksa memakai pembulatan terpisah (lihat PORTING.md). Kejanggalan perilaku versi
Dart sengaja dipertahankan demi paritas dan ditandai `// CATATAN:` di kode sumber.

### Catatan

- Untuk gerhana Matahari non-sentral, nilai `Lebar` jalur bisa sangat besar dan tak bermakna (bayangan tidak mengenai
  Bumi); perlakukan nilai di atas ±1e5 km sebagai tidak terdefinisi.

[Unreleased]: https://github.com/PersisLabs/persis-times-go/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/PersisLabs/persis-times-go/releases/tag/v0.1.0
