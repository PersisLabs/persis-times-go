package persistimes

// SalatDailyResult: port SalatDailyResult (persis_times/lib/src/model/salat/salat_daily_result.dart).
type SalatDailyResult struct {
	Subuh     SalatValue `json:"subuh"`
	Syuruk    SalatValue `json:"syuruk"`
	Duha      SalatValue `json:"duha"`
	Zuhur     SalatValue `json:"zuhur"`
	Asar      SalatValue `json:"asar"`
	Magrib    SalatValue `json:"magrib"`
	Isya      SalatValue `json:"isya"`
	NisfuLail SalatValue `json:"nisfuLail"`
}

// SalatWaktu: satu pasangan (nama, nilai) dari SalatDailyResult.AsMap.
type SalatWaktu struct {
	Nama  string     `json:"nama"`
	Nilai SalatValue `json:"nilai"`
}

// AsMap: semua waktu berurutan (subuh, syuruk, duha, zuhur, asar, magrib, isya, nisfuLail) dengan kunci nama
// Dart/TS-nya. Map Go tidak berurutan, jadi (berbeda dari Java yang mengembalikan LinkedHashMap tak-bisa-diubah)
// hasilnya slice pasangan baru setiap pemanggilan; mengubahnya tidak memengaruhi r.
func (r SalatDailyResult) AsMap() []SalatWaktu {
	return []SalatWaktu{
		{"subuh", r.Subuh},
		{"syuruk", r.Syuruk},
		{"duha", r.Duha},
		{"zuhur", r.Zuhur},
		{"asar", r.Asar},
		{"magrib", r.Magrib},
		{"isya", r.Isya},
		{"nisfuLail", r.NisfuLail},
	}
}
