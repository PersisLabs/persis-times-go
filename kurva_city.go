package persistimes

// KurvaCity: port KurvaCity (extras/kurva-visib.ts): lokasi input. Elev default 0, Tz default 7 (WIB) bila nil.
type KurvaCity struct {
	Key  string   `json:"key"`  // kunci
	Name string   `json:"name"` // nama
	Prov string   `json:"prov"` // provinsi/negara
	Lat  float64  `json:"lat"`  // lintang
	Lon  float64  `json:"lon"`  // bujur
	Elev *float64 `json:"elev"` // ketinggian (m) atau nil
	Tz   *float64 `json:"tz"`   // zona waktu (jam) atau nil
}
