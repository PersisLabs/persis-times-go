package persistimes

// KastnerInput: port KastnerInput (extras/kastner.ts): input perhitungan Kastner.
type KastnerInput struct {
	BlnH        int             `json:"blnH"`        // bulan Hijriah 1..12
	ThnH        int             `json:"thnH"`        // tahun Hijriah
	TambahHari  int             `json:"tambahHari"`  // tambahan hari dari ijtimak
	JumlahMenit int             `json:"jumlahMenit"` // jumlah menit setelah ghurub yang disimulasikan
	Mode        KastnerMode     `json:"mode"`        // mode pengamatan
	Obs         KastnerObserver `json:"obs"`         // pengamat
	Sky         KastnerOptics   `json:"sky"`         // optik untuk langit latar (VB: fkl*)
	Hilal       KastnerOptics   `json:"hilal"`       // optik untuk hilal (VB: fkh*)
}
