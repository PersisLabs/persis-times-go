package persistimes

// ContactCircle: port ContactCircle (extras/gerhana-bulan-peta.ts): satu lingkaran kontak gerhana Bulan.
type ContactCircle struct {
	Key    string      `json:"key"`    // p1, u1, u2, mx, u3, u4, p4
	Points []TitikPeta `json:"points"` // titik lingkaran
}
