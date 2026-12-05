package persistimes

import "strings"

// PrayerMethod: port PrayerMethod (persis_times/lib/src/core/prayer/prayer_method.dart). Ketinggian Matahari (hm)
// untuk Subuh dan Isya, atau Isya berbasis interval setelah Magrib (mis. Ummul Qura).
//
// Pakai metode bawaan (PrayerMethodPersatuanIslam, ...) atau PrayerMethodCustom.
type PrayerMethod struct {
	Name     string  `json:"name"`
	HmSubuh  float64 `json:"hmSubuh"`
	HmIsya   float64 `json:"hmIsya"`
	IsCustom bool    `json:"isCustom"`
	// IsyaMenitSetelahMagrib: jika tidak nil, Isya = Magrib + menit ini (HmIsya diabaikan).
	IsyaMenitSetelahMagrib *int `json:"isyaMenitSetelahMagrib"`
	// IsyaMenitSetelahMagribRamadan: jika tidak nil, dipakai menggantikan nilai di atas saat bulan Ramadan.
	IsyaMenitSetelahMagribRamadan *int `json:"isyaMenitSetelahMagribRamadan"`
}

// IsyaBerbasisInterval: true bila Isya dihitung dari interval setelah Magrib, bukan dari sudut.
func (p PrayerMethod) IsyaBerbasisInterval() bool {
	return p.IsyaMenitSetelahMagrib != nil
}

// 🔹 Metode bawaan
var (
	PrayerMethodPersatuanIslam           = PrayerMethod{Name: "Persatuan Islam", HmSubuh: -20.0, HmIsya: -18.0}
	PrayerMethodKemenagRI                = PrayerMethod{Name: "Kemenag RI", HmSubuh: -20.0, HmIsya: -18.0}
	PrayerMethodNahdlatulUlama           = PrayerMethod{Name: "Nahdlatul Ulama", HmSubuh: -20.0, HmIsya: -18.0}
	PrayerMethodMuhammadiyah             = PrayerMethod{Name: "Muhammadiyah", HmSubuh: -18.0, HmIsya: -18.0}
	PrayerMethodEgyptianGeneralAuthority = PrayerMethod{
		Name: "Egyptian General Authority of Survey", HmSubuh: -19.5, HmIsya: -17.5}
	PrayerMethodIslamicSocietyNorthAmerica = PrayerMethod{
		Name: "Islamic Society of North America", HmSubuh: -18.0, HmIsya: -18.0}
	// PrayerMethodIslamicSocietyNorthAmerica15: ISNA dengan sudut ketetapannya, Subuh −15° dan Isya −15° (juga
	// dipakai praytimes.org dan Adhan). Opsi koreksi: tidak termasuk PrayerMethodPredefined, entri
	// PrayerMethodIslamicSocietyNorthAmerica (−18°/−18°) dipertahankan agar identik dengan Dart.
	PrayerMethodIslamicSocietyNorthAmerica15 = PrayerMethod{
		Name: "Islamic Society of North America (15°)", HmSubuh: -15.0, HmIsya: -15.0}
	PrayerMethodMuslimWorldLeague               = PrayerMethod{Name: "Muslim World League", HmSubuh: -18.0, HmIsya: -17.0}
	PrayerMethodUniversityIslamicScienceKarachi = PrayerMethod{
		Name: "University of Islamic Science, Karachi", HmSubuh: -18.0, HmIsya: -18.0}

	// PrayerMethodUmmulQura: Subuh -18.5°, Isya 90 menit (120 menit saat Ramadan) setelah Magrib.
	PrayerMethodUmmulQura = PrayerMethod{
		Name:                          "Ummul Qura",
		HmSubuh:                       -18.5,
		HmIsya:                        -18.0, // pengisi saja, tidak dipakai karena Isya berbasis interval
		IsyaMenitSetelahMagrib:        Ptr(90),
		IsyaMenitSetelahMagribRamadan: Ptr(120),
	}
)

// PrayerMethodPredefined: daftar semua metode bawaan (urutan sama dengan Dart). Jangan diubah.
var PrayerMethodPredefined = []PrayerMethod{
	PrayerMethodPersatuanIslam,
	PrayerMethodKemenagRI,
	PrayerMethodNahdlatulUlama,
	PrayerMethodMuhammadiyah,
	PrayerMethodEgyptianGeneralAuthority,
	PrayerMethodIslamicSocietyNorthAmerica,
	PrayerMethodMuslimWorldLeague,
	PrayerMethodUniversityIslamicScienceKarachi,
	PrayerMethodUmmulQura,
}

// PrayerMethodCustom: pabrik metode kustom.
func PrayerMethodCustom(name string, hmSubuh, hmIsya float64) PrayerMethod {
	return PrayerMethod{Name: name, HmSubuh: hmSubuh, HmIsya: hmIsya, IsCustom: true}
}

// PrayerMethodFromName: cari metode bawaan berdasarkan nama (tidak peka huruf besar/kecil); nil bila tidak ada.
// Mengembalikan salinan metode bawaan.
func PrayerMethodFromName(name string) *PrayerMethod {
	lower := strings.ToLower(name)
	for _, method := range PrayerMethodPredefined {
		if strings.ToLower(method.Name) == lower {
			m := method
			return &m
		}
	}
	return nil
}
