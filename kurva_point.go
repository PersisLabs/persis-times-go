package persistimes

// KurvaPoint: port KurvaPoint (extras/kurva-visib.ts): posisi hilal saat ghurub di satu lokasi (_CityPoint).
type KurvaPoint struct {
	Key     string  `json:"key"`     // kunci lokasi
	Name    string  `json:"name"`    // nama
	Prov    string  `json:"prov"`    // provinsi/negara
	Daz     float64 `json:"daz"`     // beda azimut Bulan − Matahari (toposentris), dinormalkan ke (−180, 180]
	AltTopo float64 `json:"altTopo"` // tinggi hakiki (toposentris, tanpa refraksi) pusat Bulan
	AltMari float64 `json:"altMari"` // tinggi mar'i pusat Bulan
	EloGeo  float64 `json:"eloGeo"`  // elongasi geosentris
	EloTopo float64 `json:"eloTopo"` // elongasi toposentris
	SunAlt  float64 `json:"sunAlt"`  // tinggi hakiki pusat Matahari
	SunMari float64 `json:"sunMari"` // tinggi mar'i pusat Matahari
	MoonSd  float64 `json:"moonSd"`  // semidiameter Bulan
	SunSd   float64 `json:"sunSd"`   // semidiameter Matahari
	Par     float64 `json:"par"`     // paralaks tinggi Bulan (derajat)
	Belum   bool    `json:"belum"`   // true bila ghurub terjadi sebelum ijtimak geosentris
}
