package persistimes

// HariRayaBerikutnya: port HariRayaBerikutnya (extras/hari-raya.ts): tanggal hari raya berikutnya (atau hari ini);
// nil bila tidak ditemukan.
type HariRayaBerikutnya struct {
	Ramadan *TanggalHariRaya `json:"ramadan"` // 1 Ramadan
	Fitri   *TanggalHariRaya `json:"fitri"`   // 1 Syawal
	Adha    *TanggalHariRaya `json:"adha"`    // 10 Zulhijah
}
