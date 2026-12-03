package persistimes

// KurvaVisibResult: hasil KurvaVisib.ComputeKurvaVisib (extras/kurva-visib.ts).
type KurvaVisibResult struct {
	Points []KurvaPoint `json:"points"` // posisi hilal per lokasi (lokasi yang gagal dihitung dilewati)
	Meta   *KurvaMeta   `json:"meta"`   // metadata judul, atau nil bila tidak ada lokasi yang berhasil
}
