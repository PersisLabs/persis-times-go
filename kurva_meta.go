package persistimes

// KurvaMeta: port KurvaMeta (extras/kurva-visib.ts): metadata judul diagram.
type KurvaMeta struct {
	Bulan       string `json:"bulan"`       // nama bulan Hijriah + tahun
	IjtimakDate string `json:"ijtimakDate"` // tanggal ijtimak (WIB)
	IjtimakTime string `json:"ijtimakTime"` // jam ijtimak (WIB)
	HitungDate  string `json:"hitungDate"`  // tanggal hitung (WIB)
}
