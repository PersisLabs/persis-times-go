package persistimes

// KurvaVisibParams: port KurvaVisibParams (extras/kurva-visib.ts): parameter KurvaVisib.ComputeKurvaVisib.
type KurvaVisibParams struct {
	BlnH    int         `json:"blnH"`    // bulan Hijriah
	ThnH    int         `json:"thnH"`    // tahun Hijriah
	TbhHari int         `json:"tbhHari"` // tambahan hari dari ijtimak
	Cities  []KurvaCity `json:"cities"`  // daftar lokasi
}
