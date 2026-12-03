package persistimes

// RentangRamadan: hasil RamadanHelper.Rentang (extras/hari-raya.ts).
type RentangRamadan struct {
	Awal  int `json:"awal"`  // CJDN 1 Ramadan
	Akhir int `json:"akhir"` // CJDN 1 Syawal (eksklusif)
}
