# Panduan port Go

Port Go ini menerjemahkan **port Java** `io.github.persislabs:persis-times`
(lokal: `~/WebstormProjects/persis-times-java/src/main/java/io/github/persislabs/persistimes`), yang sudah terbukti
identik dengan package Dart `persis_times` 1.0.47 di 16.073 kasus fixture. Java dipilih sebagai sumber karena bertipe
dan semantik angkanya sudah diselesaikan (helper `Dart.*`). Bila Java meragukan, bandingkan dengan port TypeScript
(`~/WebstormProjects/falak-libs/packages/persis-times/src`) atau Dart asli
(`~/.pub-cache/hosted/pub.dev/persis_times-1.0.47/lib/src`). Kebenaran diuji lewat fixture paritas
[PersisLabs/persis-times-fixtures](https://github.com/PersisLabs/persis-times-fixtures).

**Aturan utama:** terjemahkan baris per baris. Jangan "merapikan" rumus: urutan operasi floating-point harus sama
supaya hasil identik. Jangan memperbaiki bug Dart; pertahankan dan pindahkan komentar `// CATATAN:`.

## Target & alat

- **Go 1.26** (direktif `go 1.26`). Boleh: generics, `range` atas int/func, builtin `min`/`max`, `slices`, `maps`.
- Satu paket `persistimes` di akar repo; data biner di `internal/data` (`go:embed`). Tanpa dependency.
- Go di mesin ini: `~/.zshrc` mengekspor `GOROOT` yang basi; jalankan `env -u GOROOT go ...`.
- Wajib bersih: `gofmt -l .` kosong, `go vet ./...`, `go test ./...`.
- Fixture: `go run ./scripts/fetch-fixtures` (sekali) → `testdata/fixtures/`.
- Tanpa header file (aturan header hanya untuk Java). Komentar/godoc dalam Bahasa Indonesia, seperti Javadoc Java.

## Struktur & penamaan

| Java | Go |
|---|---|
| class `SunFunction` (paket mana pun) | `type SunFunction struct{...}` di `sun_function.go` (snake_case nama class) |
| method instance `jdkm(...)` | method `Jdkm(...)` (huruf pertama saja yang dikapitalkan: `deltaT`→`DeltaT`, `qOdeh`→`QOdeh`) |
| method `private` | method tak-ekspor (`applyIhtiyath`) pada tipe yang sama |
| class utilitas static (`final`, constructor `private`, mis. `VisibilityEngine`, `SafeMath`) | `type visibilityEngine struct{}` + `var VisibilityEngine visibilityEngine`; method static → method: `VisibilityEngine.QOdeh(...)` |
| method static pada class biasa (`PrayerMethod.custom`) | fungsi paket `PrayerMethodCustom(...)` (nama class + nama method) |
| konstanta publik `PrayerMethod.PERSATUAN_ISLAM`, `JulianDay.NAMA_BULAN_HIJRIAH` | `var PrayerMethodPersatuanIslam`, `var NamaBulanHijriah` (prefiks nama class kecuali sudah unik dan jelas) |
| konstanta/helper `private static` | identifier tak-ekspor berprefiks nama class (`salatServiceFoo`) **atau** method tak-ekspor; jangan nama generik (`helper`, `clamp`) karena satu paket dipakai bersama |
| field publik `mf` (instance lain) | field `Mf MathFunction` (nilai, bukan pointer) |
| `record Foo(double a, Double b)` | `type Foo struct { A float64 `json:"a"`; B *float64 `json:"b"` }` |
| `final class` berfield publik | struct dengan field ekspor + tag json |
| `enum SalatStatus { NORMAL("normal") ... value() }` | `type SalatStatus string` + `const SalatStatusNormal SalatStatus = "normal"`; method enum lain (`label()`) → method |
| `toJson()` / `toMap()` | `ToJSON() map[string]any` / `ToMap() map[string]any` (harness memakainya) |

- **Tag json wajib** pada setiap field struct model: nama komponen/field Java persis (= kunci TS/Dart di fixture).
  Harness menormalisasi struct lewat tag json.
- Nilai nol harus bisa dipakai bila Java constructor-nya kosong (`var sf persistimes.SunFunction`). Bila constructor
  Java melakukan kerja (cache, parameter), sediakan `NewFoo(...)`.
- **Class Java bercache** (field mutable yang menyimpan hasil terakhir, mis. `SunFunction`, `MoonCalculator`) → method
  dengan receiver pointer (`func (s *SunFunction) ...`); nilai nol tetap siap pakai, field bertipe nilai
  (`Sn SunFunction`) tetap boleh. Tulis di godoc bahwa satu nilai tidak aman dipakai bersamaan dari beberapa goroutine.
  Pemakai: simpan class bercache sebagai field/variabel lalu panggil lewat alamatnya (`s.Sn.Foo()` bekerja karena
  field addressable).
- **Tabel data** dimuat malas: `var fooTables = sync.OnceValue(func() *fooData { ... dataTable(...) ... })`, jangan di
  inisialisasi paket.
- **API nyaman Java 0.2.0** (Ihtiyath, jadwal bertipe): builder Java → struct literal Go (`Ihtiyath{Subuh: 2}`);
  `LocalDate` → `time.Time`.
- Identifier tak-ekspor tingkat paket yang sudah ada (jangan dibuat ulang): lihat `dart.go`, `mathx.go`
  (`floor`, `abs`), `julian_day.go` (`hijriEpoch`, `cleanOpt`, ...), `math_function.go` (`pick`, `interp5Core`).

## API

- **Overload Java → satu fungsi Go dengan daftar parameter terlengkap.** Pemanggil mengisi nilai default secara
  eksplisit (`mf.Dhhm(x, "HH:MM", 0, "")`). Tulis default Dart di godoc (`// Default Dart: optResult "HH:MM", ...`).
  Pengecualian: API nyaman Java 0.2.0 (`Ihtiyath`, `LocalDate`, `jadwalSalat`, `jdKeHijriah`) → fungsi dengan nama
  sendiri (`JdKeHijriah` + `JdKeHijriahDengan`).
- `Double`/`Integer`/`Boolean` (nullable) → `*float64`/`*int`/`*bool`; `nil` = tidak ada. Helper `Ptr(v)`.
  `double`/`int` pasti → `float64`/`int`.
- `Object` (mis. `jdkh`) → `any`, didokumentasikan.
- `double[]` → `[]float64`, `double[][]` → `[][]float64`, `List<T>` → `[]T`.
  `Map<String, T>` → `map[string]T`; **bila urutan iterasi berpengaruh** (dicetak, diiterasi untuk membangun
  output), simpan urutan secara eksplisit (slice pasangan atau slice kunci).
- `java.time.LocalDate` → `time.Time` (hanya `Year()/Month()/Day()` yang dipakai; dokumentasikan).
- Callback `java.util.function.*` → tipe fungsi Go.
- **Exception:** input publik tidak valid (`IllegalArgumentException`, `StateError` Kastner) → nilai `error`
  terakhir. Crash internal ala Dart (`Dart.toInt` NaN, `Integer.parseInt` gagal) → panic lewat `dartToInt`/`atoi`.
  Harness menganggap error **dan** panic sebagai "melempar".

## Semantik angka: WAJIB

| Java | Go | Catatan |
|---|---|---|
| `Dart.mod(a, b)` | `dartMod(a, b)` | Euclidean, hasil ≥ 0 |
| `a % b` (double) | `math.Mod(a, b)` | = remainder JS/Java |
| `Dart.round(x)` | `dartRound(x)` | .5 menjauhi nol. **Jangan** `math.Round` untuk angka negatif .5 (sama) — tetap pakai `dartRound` agar konsisten |
| `Dart.idiv`, `Dart.trunc`, `Dart.toInt` | `dartIdiv`, `dartTrunc`, `dartToInt` | `dartToInt` panic untuk NaN/±Inf |
| `Dart.str`, `Dart.jsStr`, `Dart.toFixed` | `dartStr`, `jsStr`, `toFixed` | **jangan** `fmt`/`strconv` untuk angka yang masuk ke output |
| `Dart.padStart`, `Dart.parseFloat`, `Dart.clamp` | `padStart`, `parseFloat`, `dartClamp`/`dartClampInt` | |
| `Dart.isFiniteNum(Double)`, `Double.isFinite` | `isFiniteNum(*float64)`, `isFinite(x)` | |
| `Math.floor/ceil/abs/sqrt/sin/cos/tan/asin/acos/atan/atan2/pow/hypot/log/log10/cbrt/exp` | `math.*` | `floor`/`abs` singkatan tersedia |
| `Math.min/max` | `math.Min/Max` | NaN menular seperti Java/JS |
| `Math.signum` | `jsSign` | |
| `Math.round(x)` | `math.Floor(x + 0.5)` | |
| `Math.toRadians(x)` / `Math.toDegrees(x)` | `x * (math.Pi / 180)` / `x * (180 / math.Pi)` | sama dengan implementasi JDK |
| `Math.PI` | `math.Pi` | |
| `Double.NaN`, `Double.POSITIVE_INFINITY`, `Double.MAX_VALUE` | `math.NaN()`, `math.Inf(1)`, `math.MaxFloat64` | |
| `Integer.parseInt(s)` | `atoi(s)` | panic seperti exception |
| `"" + i` (int) | `strconv.Itoa(i)` | |
| `(int) x` | `int(x)` | sama: potong ke arah nol |
| `1 / 2` (int Java) | `1 / 2` (int Go) | sama; tetapi **Go tidak mengonversi otomatis**: `float64(i)` di posisi yang sama dengan promosi Java |

- Go ketat soal tipe: setiap campuran `int` dan `double` di Java harus diberi `float64(...)` tepat di tempat Java
  mempromosikan, supaya urutan operasi sama.
- **Konstanta tak bertipe Go dihitung dengan presisi tak terbatas.** `x * (1.0 / 3.0)` di Go sama dengan Java (konstanta
  dibulatkan sekali ke float64), tetapi ekspresi konstanta panjang seperti `2 * math.Pi / 360 * 1e-3` bisa berbeda 1 ULP
  dari Java yang menghitung kiri-ke-kanan di double. Bila ekspresi hanya berisi konstanta, pertahankan bentuknya;
  bila ragu, pecah ke variabel `float64`.
- Di arm64 Go boleh menggabungkan `x*y + z` menjadi FMA (beda ≤ 1 ULP). Toleransi relatif 1e-9 menampungnya; jangan
  menambahkan konversi `float64(...)` hanya untuk mencegah FMA kecuali ada fixture yang gagal karenanya.
  Pengecualian yang sudah terbukti: suku besar sebelum di-mod, mis. GMST `280.46061837 + 360.98564736629*(jd-2451545)`
  (~1e8°) → `float64(360.98564736629 * (jd - 2451545.0))` dengan komentar `// CATATAN Go: cegah FMA`. Bila uji gagal
  tipis (~1e-8) hanya di arm64/jd jauh dari J2000, cari pola ini.
- **Menemukan FMA penyebab kegagalan** (arm64): pertama pastikan FMA biang keladinya —
  `go test -gcflags=all=-d=fmahash=n -run TestX .` (semua FMA dimatikan) harus lolos. **Sufiks hash MENYALAKAN FMA
  hanya di titik yang hash-nya cocok** (sisanya dimatikan), jadi cari sufiks yang uji-nya **masih gagal**: mulai dari
  `0` / `1`, lalu tambahkan bit di depan (`00`/`10`, ...) selama gagal, sampai satu titik.
  `-d=fmahash=v<sufiks>` mencetak `fmahash triggered file.go:baris:kolom`. (Sufiks yang membuat uji lolos tidak berarti
  apa-apa: titik penyebabnya hanya tidak ikut dinyalakan.) Bungkus perkalian di titik itu dengan `float64(...)` dan beri
  `// CATATAN Go: cegah FMA`. Contoh: GMST, bujur rata-rata Bulan `w` dan fase suku utama `l001` di
  `moon_longitude.go`.
- **libm Go ≠ fdlibm Java** di beberapa argumen (mis. `math.Cos(π/2)`, `math.Atan` argumen sangat besar) beda beberapa
  ULP. Bila itu membalik cabang (argumen `acos` keluar [-1, 1], hasil null vs angka), pakai reduksi argumen ala fdlibm
  seperti `arah_kiblat_trig.go`, hanya di titik yang sensitif.

## String

- Java `s.length()`/`charAt`/`substring` pada teks berisi `°`, `’`, `”` (UTF-8 multibyte di Go!) → pakai rune
  (`utf8.RuneCountInString`, `[]rune`). Untuk teks ASCII, indeks byte aman.
- `toUpperCase(Locale.ROOT)` → `strings.ToUpper`, `replace(a, b)` → `strings.ReplaceAll`,
  `split("\\|", -1)` → `strings.Split(s, "|")`. **Awas:** `split(regex)` Java tanpa `-1` membuang string kosong di
  akhir; tiru perilakunya.
- `String.format(Locale.ROOT, ...)` → hanya untuk format yang tidak menyentuh angka paritas; selain itu helper di atas.

## Koleksi

- `list.sort(cmp)` (stabil) → `slices.SortStableFunc`. `LinkedHashMap` → map + urutan eksplisit bila urutan dipakai.
- `stream().map(...).toList()` → loop biasa.

## Uji paritas

- Per area: `<area>_parity_test.go` dengan `func Test<Area>Parity(t *testing.T)` yang memanggil
  `runParity(t, "<area>", func(fn string, a args) (any, error) { switch fn { ... } })`.
  Terjemahkan dispatch dari `~/WebstormProjects/persis-times-java/src/test/java/io/github/persislabs/persistimes/<Area>ParityTest.java`
  (termasuk serialisasi eksplisit dan opsi `markDegenerate`/toleransi khusus → `runParityWith`).
- Argumen: `a.D(i)` float64, `a.Dn(i)` *float64, `a.I(i)` int, `a.In(i)` *int, `a.S(i)`, `a.B(i)`, `a.Bn(i)`,
  `a.Map(i)` map[string]any, `a.List(i)`, `a.Doubles(i)`, `a.IsNull(i)`, `a.Len()`.
- Normalisasi hasil Go otomatis (`norm` di `harness_test.go`): `ToJSON()`/`ToMap()` bila ada, struct → map lewat tag
  json, pointer nil → null, enum string → string, slice → list, angka → float64 (NaN/±Inf → string).
- Jalankan satu area: `env -u GOROOT go test -run TestAstroParity -v .`
