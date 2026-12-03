package persistimes

// KastnerObserver: port KastnerObserver (extras/kastner.ts): lokasi pengamat. Lon timur positif, Lat utara positif
// (derajat desimal). Name format VB "NEGARA Kota". Default Java (konstruktor 3 argumen): Elev 0, Tz 7, Temp 10,
// Pres 1010 — lihat NewKastnerObserver.
type KastnerObserver struct {
	Name string  `json:"name"` // nama lokasi
	Lat  float64 `json:"lat"`  // lintang
	Lon  float64 `json:"lon"`  // bujur
	Elev float64 `json:"elev"` // ketinggian (m)
	Tz   float64 `json:"tz"`   // zona waktu (jam)
	Temp float64 `json:"temp"` // suhu (°C)
	Pres float64 `json:"pres"` // tekanan (mbar)
}

// NewKastnerObserver: pengamat dengan Elev 0, Tz 7, Temp 10, Pres 1010.
func NewKastnerObserver(name string, lat, lon float64) KastnerObserver {
	return KastnerObserver{Name: name, Lat: lat, Lon: lon, Elev: 0, Tz: 7, Temp: 10, Pres: 1010}
}
