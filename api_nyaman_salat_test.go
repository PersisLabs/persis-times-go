package persistimes

import (
	"reflect"
	"slices"
	"testing"
	"time"
)

// API bertipe (Ihtiyath, SalatHarian, TanggalHijriah) harus identik dengan API paritas. Terjemahan
// ApiNyamanTest.java.

const (
	apiNyamanJakartaLon = 106.8456
	apiNyamanJakartaLat = -6.2088
)

// apiNyamanSama: bandingkan lewat norm supaya NaN == NaN (seperti Double.equals di record Java).
func apiNyamanSama(t *testing.T, label string, got, want any) {
	t.Helper()
	if g, w := norm(got), norm(want); !reflect.DeepEqual(g, w) {
		t.Fatalf("%s: %s ≠ %s", label, show(g), show(w))
	}
}

func TestApiNyamanJdKeHijriahSamaDenganJdkh(t *testing.T) {
	var jd JulianDay
	n := 0
	for j := 1_948_000.3; j < 2_600_000; j += 97.37 {
		for _, tz := range []float64{-11, 0, 3.5, 7, 14} {
			for e := 1; e <= 2; e++ {
				for l := 1; l <= 4; l++ {
					h := jd.JdKeHijriahDengan(j, tz, e, l)
					fe, fl := float64(e), float64(l)
					got := []any{h.Tanggal, h.Bulan, h.Tahun, h.NamaBulan, h.NamaHari, h.Format()}
					want := []any{jd.Jdkh(j, tz, fe, fl, "TGLH"), jd.Jdkh(j, tz, fe, fl, "BLNH"),
						jd.Jdkh(j, tz, fe, fl, "THNH"), jd.Jdkh(j, tz, fe, fl, "NMBLNH"), jd.Jdkh(j, tz, fe, fl, "HRH"),
						jd.Jdkh(j, tz, fe, fl, "")}
					if !reflect.DeepEqual(got, want) {
						t.Fatalf("jd %v tz %v e %d l %d: %v ≠ %v", j, tz, e, l, got, want)
					}
					n++
				}
			}
		}
	}
	if got, want := jd.JdKeHijriah(2_461_377.5, 7).Format(), jd.Jdkh(2_461_377.5, 7, 2, 2, ""); got != want {
		t.Fatalf("default: %v ≠ %v", got, want)
	}
	if n <= 100_000 {
		t.Fatalf("hanya %d kasus", n)
	}
}

func TestApiNyamanCjdnKeHijriahSamaDenganCjdnkh(t *testing.T) {
	var jd JulianDay
	for c := 1_948_000.0; c < 2_600_000; c += 13 {
		for e := 1; e <= 2; e++ {
			for l := 1; l <= 4; l++ {
				h := jd.CjdnKeHijriahDengan(c, e, l)
				fe, fl := float64(e), float64(l)
				got := []any{h.Tanggal, h.Bulan, h.Tahun, h.NamaBulan, h.NamaHari, h.Pasaran}
				want := []any{jd.Cjdnkh(c, fe, fl, "TGLH"), jd.Cjdnkh(c, fe, fl, "BLNH"), jd.Cjdnkh(c, fe, fl, "THNH"),
					jd.Cjdnkh(c, fe, fl, "NMBLNH"), jd.Cjdnkh(c, fe, fl, "HARI"), jd.Cjdnkh(c, fe, fl, "PASARAN")}
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("cjdn %v e %d l %d: %v ≠ %v", c, e, l, got, want)
				}
			}
		}
		if jd.CjdnKeHijriahDengan(c, 2, 2) != jd.CjdnKeHijriah(c) {
			t.Fatalf("cjdn %v: default bukan (2, 2)", c)
		}
	}
}

func TestApiNyamanIhtiyath(t *testing.T) {
	if got := (Ihtiyath{Subuh: 2, Magrib: 3}); got != (Ihtiyath{2, 0, 0, 0, 3, 0}) {
		t.Fatalf("literal: %+v", got)
	}
	if got := IhtiyathSemua(2); got != (Ihtiyath{2, 2, 2, 2, 2, 2}) {
		t.Fatalf("IhtiyathSemua: %+v", got)
	}
	ubah := IhtiyathSemua(2)
	ubah.Isya = 7
	if ubah != (Ihtiyath{2, 2, 2, 2, 2, 7}) {
		t.Fatalf("salinan diubah: %+v", ubah)
	}
	if (Ihtiyath{}) != (Ihtiyath{0, 0, 0, 0, 0, 0}) {
		t.Fatal("nilai nol bukan tanpa ihtiyath")
	}
}

func TestApiNyamanWaktuSalatHarianDenganIhtiyath(t *testing.T) {
	var salat SalatService
	iht := Ihtiyath{2, 1, 3, 4, 2, 5}
	for _, m := range PrayerMethodPredefined {
		for bln := 1; bln <= 12; bln++ {
			for _, lat := range []float64{apiNyamanJakartaLat, 21.42, 59.91, 68.0} {
				lama := salat.WaktuSalatHarian(15, bln, 2027, apiNyamanJakartaLon, lat, 8, 7, m,
					Ptr(2), Ptr(1), Ptr(9), Ptr(3), Ptr(4), Ptr(2), Ptr(5), Ptr(9), nil)
				apiNyamanSama(t, m.Name+" ihtiyath", salat.WaktuSalatHarianIhtiyath(15, bln, 2027,
					apiNyamanJakartaLon, lat, 8, 7, m, iht, nil), lama)
				apiNyamanSama(t, m.Name+" tanggal", salat.WaktuSalatHarianTanggal(
					time.Date(2027, time.Month(bln), 15, 0, 0, 0, 0, time.UTC), apiNyamanJakartaLon, lat, 8, 7, m, iht),
					lama)
				for _, ramadan := range []bool{true, false} {
					apiNyamanSama(t, m.Name+" ramadan",
						salat.WaktuSalatHarianIhtiyath(15, bln, 2027, apiNyamanJakartaLon, lat, 8, 7, m, iht, &ramadan),
						salat.WaktuSalatHarian(15, bln, 2027, apiNyamanJakartaLon, lat, 8, 7, m,
							Ptr(2), Ptr(1), nil, Ptr(3), Ptr(4), Ptr(2), Ptr(5), nil, &ramadan))
				}
			}
			apiNyamanSama(t, m.Name+" tanpa ihtiyath",
				salat.WaktuSalatHarianTanggal(time.Date(2027, time.Month(bln), 15, 0, 0, 0, 0, time.UTC),
					apiNyamanJakartaLon, apiNyamanJakartaLat, 8, 7, m, Ihtiyath{}),
				salat.WaktuSalatHarian(15, bln, 2027, apiNyamanJakartaLon, apiNyamanJakartaLat, 8, 7, m,
					nil, nil, nil, nil, nil, nil, nil, nil, nil))
		}
	}
}

func TestApiNyamanJadwalSalatSamaDenganGetSalatRange(t *testing.T) {
	var salat SalatService
	iht := Ihtiyath{2, 1, 3, 4, 2, 5}
	tgl := func(y, m, d int) time.Time { return time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC) }
	// Melewati akhir Februari, awal Ramadhan 1448 H (deteksi Ramadan per hari), dan pergantian tahun.
	for _, m := range []PrayerMethod{PrayerMethodPersatuanIslam, PrayerMethodUmmulQura} {
		lama := salat.GetSalatRange(25, 1, 2027, 15, 3, 2027, apiNyamanJakartaLon, apiNyamanJakartaLat, 8, 7, m,
			Ptr(2), Ptr(1), Ptr(9), Ptr(3), Ptr(4), Ptr(2), Ptr(5), Ptr(9))
		baru := salat.JadwalSalat(tgl(2027, 1, 25), tgl(2027, 3, 15), apiNyamanJakartaLon, apiNyamanJakartaLat, 8, 7,
			m, iht)
		if len(lama) != len(baru) {
			t.Fatalf("%s: panjang %d ≠ %d", m.Name, len(baru), len(lama))
		}
		tt := tgl(2027, 1, 25)
		for i, h := range baru {
			if !h.TanggalMasehi().Equal(tt) {
				t.Fatalf("%s[%d]: tanggal %v ≠ %v", m.Name, i, h.TanggalMasehi(), tt)
			}
			if lama[i]["jd"] != h.Jd {
				t.Fatalf("%s[%d]: jd %v ≠ %v", m.Name, i, h.Jd, lama[i]["jd"])
			}
			for _, w := range h.Waktu.AsMap() {
				var v any = w.Nilai.Status.Value()
				if w.Nilai.IsNormal() {
					v = *w.Nilai.Time
				}
				apiNyamanSama(t, m.Name+" "+w.Nama, v, lama[i][w.Nama])
			}
			tt = tt.AddDate(0, 0, 1)
		}
	}
	if n := len(salat.JadwalSalat(tgl(2026, 12, 31), tgl(2026, 12, 31), apiNyamanJakartaLon, apiNyamanJakartaLat, 8,
		7, PrayerMethodKemenagRI, Ihtiyath{})); n != 1 {
		t.Fatalf("satu hari: %d baris", n)
	}
	if n := len(salat.JadwalSalat(tgl(2027, 1, 2), tgl(2027, 1, 1), apiNyamanJakartaLon, apiNyamanJakartaLat, 8,
		7, PrayerMethodKemenagRI, Ihtiyath{})); n != 0 {
		t.Fatalf("rentang terbalik: %d baris", n)
	}
}

func TestApiNyamanAsMapBerurutan(t *testing.T) {
	var salat SalatService
	r := salat.WaktuSalatHarianTanggal(time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC), apiNyamanJakartaLon,
		apiNyamanJakartaLat, 8, 7, PrayerMethodPersatuanIslam, Ihtiyath{})
	m := r.AsMap()
	var nama []string
	for _, w := range m {
		nama = append(nama, w.Nama)
	}
	if want := []string{"subuh", "syuruk", "duha", "zuhur", "asar", "magrib", "isya", "nisfuLail"}; !slices.Equal(nama, want) {
		t.Fatalf("urutan %v", nama)
	}
	apiNyamanSama(t, "isya", m[6].Nilai, r.Isya)
	// Mengubah hasil AsMap tidak memengaruhi r (setara "tidak bisa diubah" di Java).
	m[0].Nilai = r.Isya
	apiNyamanSama(t, "subuh tetap", r.AsMap()[0].Nilai, r.Subuh)
}

func TestApiNyamanPrayerMethodFromNameSalinan(t *testing.T) {
	p := PrayerMethodFromName("ummul qura")
	if p == nil || p.Name != "Ummul Qura" || !p.IsyaBerbasisInterval() {
		t.Fatalf("FromName: %+v", p)
	}
	p.Name = "diubah"
	if PrayerMethodUmmulQura.Name != "Ummul Qura" {
		t.Fatal("FromName mengembalikan alias ke metode bawaan")
	}
	if PrayerMethodFromName("tidak ada") != nil {
		t.Fatal("nama tak dikenal harus nil")
	}
}
