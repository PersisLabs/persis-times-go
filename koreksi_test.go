package persistimes

import (
	"math"
	"slices"
	"testing"
)

// Opsi koreksi (opt-in) untuk perilaku Dart persis_times 1.0.47 yang menyimpang dari rujukan (falak-libs#21, #22).
// Perilaku bawaan tetap identik dengan Dart (diuji paritas di test lain); di sini hanya jalur koreksinya.

// koreksiPakaiModel: aktifkan model ΔT untuk satu test dan kembalikan ke bawaan setelahnya (state global).
func koreksiPakaiModel(t *testing.T, m DeltaTModel) {
	t.Helper()
	DynamicalTimeSetModel(m)
	t.Cleanup(func() { DynamicalTimeSetModel(DeltaTModelPersis) })
}

func koreksiDekat(t *testing.T, nama string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) >= tol {
		t.Errorf("%s = %v, ingin %v ± %v", nama, got, want, tol)
	}
}

func TestKoreksiDeltaTBawaan(t *testing.T) {
	var jd JulianDay
	var dt DynamicalTime
	if DynamicalTimeModel() != DeltaTModelPersis {
		t.Fatalf("model bawaan = %q", DynamicalTimeModel())
	}
	// Nilai 1857 yang keliru di Dart tetap dipertahankan.
	if v := dt.DeltaT(jd.Kmjd(1, 4, 1857, 0, 0)); v >= -50000 {
		t.Errorf("ΔT bawaan 1857 = %v, ingin < -50000", v)
	}
}

func TestKoreksiDeltaTModel(t *testing.T) {
	koreksiPakaiModel(t, DeltaTModelKoreksi)
	var jd JulianDay
	var dt DynamicalTime
	if DynamicalTimeModel() != DeltaTModelKoreksi {
		t.Fatalf("model = %q", DynamicalTimeModel())
	}
	// Nilai acuan NASA (deltatpoly2004) untuk awal tahun (toBeCloseTo(x, 0) = selisih < 0,5).
	at := func(y float64) float64 { return dt.DeltaT2(jd.Kmjd(1, 1, y, 0, 0)) }
	koreksiDekat(t, "ΔT 1830", at(1830), 7.6, 0.5)  // 1800–1860 (Dart: suku t⁶ ×10)
	koreksiDekat(t, "ΔT 1890", at(1890), -6.2, 0.5) // 1860–1900 (Dart: suku t⁵ ×10)
	koreksiDekat(t, "ΔT 1915", at(1915), 17.3, 0.5) // 1900–1920 (Dart: suku t⁴ hilang)
	// Rentang tabel IERS: 2026 = 32,184 + 37 − (UT1−UTC) ≈ 69,2 s (toBeCloseTo(x, 1) = selisih < 0,05).
	koreksiDekat(t, "ΔT 2026-07", dt.DeltaT(jd.Kmjd(1, 7, 2026, 0, 0)), 69.2, 0.05)
	// Tanpa lompatan saat keluar dari tabel dan di ujung peralihan 2050.
	if d := math.Abs(dt.DeltaT(jd.Kmjd(1, 12, 2027, 0, 0)) - dt.DeltaT(jd.Kmjd(1, 2, 2028, 0, 0))); d >= 0.5 {
		t.Errorf("lompatan 2027/2028 = %v", d)
	}
	if d := math.Abs(dt.DeltaT(jd.Kmjd(1, 11, 2049, 0, 0)) - dt.DeltaT(jd.Kmjd(1, 2, 2050, 0, 0))); d >= 0.5 {
		t.Errorf("lompatan 2049/2050 = %v", d)
	}
	// Di luar 1600–2005 (dan di luar tabel) sama dengan polinom Dart.
	far := jd.Kmjd(1, 1, 1500, 0, 0)
	DynamicalTimeSetModel(DeltaTModelPersis)
	dart := dt.DeltaT(far)
	if k := dt.DeltaTKoreksi(far); k != dart {
		t.Errorf("ΔT koreksi 1500 = %v, ingin %v", k, dart)
	}
}

func TestKoreksiKalender1246Sampai1276(t *testing.T) {
	if testing.Short() {
		t.Skip("lambat")
	}
	koreksiPakaiModel(t, DeltaTModelKoreksi)
	var c CalendarService
	kriteria := map[string]func(m, y int) float64{
		"MABIMS":       c.AbqMabims,
		"WujudulHilal": c.AbqWujudulHilal,
		"UmmulQura":    c.AbqUmmulQura,
		"Turki":        c.AbqTurki,
	}
	for nama, abq := range kriteria {
		prev := math.Floor(abq(12, 1245) + 0.5)
		for y := 1246; y <= 1276; y++ {
			for m := 1; m <= 12; m++ {
				s := math.Floor(abq(m, y) + 0.5)
				if n := s - prev; n != 29 && n != 30 {
					t.Errorf("%s %d/%d H: panjang bulan sebelumnya %v hari", nama, m, y, n)
				}
				prev = s
			}
		}
	}
}

func TestKoreksiISNA15(t *testing.T) {
	m := PrayerMethodIslamicSocietyNorthAmerica15
	if m.HmSubuh != -15 || m.HmIsya != -15 {
		t.Errorf("ISNA 15° = %v/%v", m.HmSubuh, m.HmIsya)
	}
	if PrayerMethodIslamicSocietyNorthAmerica.HmSubuh != -18 {
		t.Errorf("ISNA bawaan berubah: %v", PrayerMethodIslamicSocietyNorthAmerica.HmSubuh)
	}
	for _, p := range PrayerMethodPredefined {
		if p.Name == m.Name {
			t.Errorf("ISNA 15° tidak boleh ada di PrayerMethodPredefined")
		}
	}
	if PrayerMethodFromName(m.Name) != nil {
		t.Errorf("PrayerMethodFromName tidak boleh menemukan ISNA 15°")
	}
}

func TestKoreksiHisabTrue(t *testing.T) {
	var h HisabAwalBulanService
	dart := h.Hitung(9, 1447, 106.8456, -6.2088, 7, 8, 1010, 27, 0, 0).MoonGeo
	fix := h.HitungDengan(9, 1447, 106.8456, -6.2088, 7, 8, 1010, 27, 0, 0, true).MoonGeo
	if dart.LongitudeTrue != dart.LongitudeApparent {
		t.Errorf("bawaan: longitudeTrue %v ≠ longitudeApparent %v", dart.LongitudeTrue, dart.LongitudeApparent)
	}
	if fix.LongitudeApparent != dart.LongitudeApparent {
		t.Errorf("koreksi mengubah longitudeApparent: %v ≠ %v", fix.LongitudeApparent, dart.LongitudeApparent)
	}
	// Apparent − True = Δψ (+ aberasi kecil), beberapa detik busur.
	diff := math.Abs(fix.LongitudeApparent-fix.LongitudeTrue) * 3600
	if diff <= 1 || diff >= 20 {
		t.Errorf("apparent − true = %v″, ingin 1″–20″", diff)
	}
}

func TestKoreksiJarakKiblatRataRata(t *testing.T) {
	var ak ArahKiblat
	eq := ak.JarakQiblatSpherical(106.8456, -6.2088)
	rata := ak.JarakQiblatSphericalRataRata(106.8456, -6.2088, ArahKiblatRRataRataKm)
	koreksiDekat(t, "jarak R rata-rata", rata, eq*ArahKiblatRRataRataKm/6378.137, 1e-9)
	koreksiDekat(t, "jarak R 6371", ak.JarakQiblatSphericalRataRata(106.8456, -6.2088, 6371), eq*6371/6378.137, 1e-9)
	// Lebih dekat ke jarak elipsoid Vincenty daripada versi jari-jari ekuator.
	vincenty := ak.ArahQiblaVincenty(106.8456, -6.2088, "Dist") / 1000
	if math.Abs(rata-vincenty) >= math.Abs(eq-vincenty) {
		t.Errorf("jarak rata-rata %v tidak lebih dekat ke Vincenty %v daripada %v", rata, vincenty, eq)
	}
}

func TestKoreksiRashdulBulan(t *testing.T) {
	var ak ArahKiblat
	var mo MoonFunction
	var dt DynamicalTime
	lonK := 39.0 + 49.0/60.0 + 34.27/3600.0
	lha := func(jd float64) float64 {
		v := math.Mod(math.Mod(mo.MoonGeocentricGreenwichHourAngle(jd, dt.DeltaT(jd))+lonK, 360)+360, 360)
		if v > 180 {
			return v - 360
		}
		return v
	}
	fix := ak.RashdulQiblatBulanDengan(2026, 7, true)
	dart := ak.RashdulQiblatBulan(2026, 7)
	if len(fix) != 5 {
		t.Fatalf("jumlah kejadian koreksi = %d, ingin 5", len(fix))
	}
	for _, e := range fix {
		if a := math.Abs(lha(e.Jd)); a >= 1e-3 {
			t.Errorf("koreksi jd %v: |LHA| = %v°", e.Jd, a)
		}
		if math.Abs(e.Deklinasi-21.4225) > 0.5 {
			t.Errorf("koreksi jd %v: deklinasi %v", e.Jd, e.Deklinasi)
		}
	}
	for _, e := range dart {
		if a := math.Abs(lha(e.Jd)); a <= 160 {
			t.Errorf("bawaan jd %v: |LHA| = %v°, ingin > 160° (kulminasi bawah)", e.Jd, a)
		}
	}
	// Lewat QiblaService.
	var qs QiblaService
	r := qs.GetRashdulBulanRangeDengan(2026, 2026, 7, true)
	got := make([]float64, 0, len(r.Data[0].Events))
	for _, e := range r.Data[0].Events {
		got = append(got, e.Jd)
	}
	want := make([]float64, 0, len(fix))
	for _, e := range fix {
		want = append(want, e.Jd)
	}
	if !slices.Equal(got, want) {
		t.Errorf("QiblaService = %v, ingin %v", got, want)
	}
}
