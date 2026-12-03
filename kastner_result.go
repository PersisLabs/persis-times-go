package persistimes

import (
	"strconv"
	"strings"
)

// KastnerResult: port KastnerResult (extras/kastner.ts): hasil perhitungan Kastner.
type KastnerResult struct {
	Mode      KastnerMode `json:"mode"`
	NamaBulan string      `json:"namaBulan"`
	ThnH      int         `json:"thnH"`
	Lokasi    string      `json:"lokasi"` // judul lokasi (sebelum tanggal)
	Masehi    string      `json:"masehi"`
	SunsetStr string      `json:"sunsetStr"`
	Menit     []int       `json:"menit"` // menit sejak ghurub (sumbu x)
	// Dm: Dm[0] k = 0,2 (bersih); Dm[1] k = 0,4 (moderat); Dm[2] k = 0,6 (kotor).
	Dm       [][]float64 `json:"dm"`
	TwSipil  int         `json:"twSipil"`  // menit akhir senja sipil (−1 = tidak tercapai)
	TwNaut   int         `json:"twNaut"`   // menit akhir senja nautikal (−1 = tidak tercapai)
	TwAstro  int         `json:"twAstro"`  // menit akhir senja astronomis (−1 = tidak tercapai)
	FirstStr []string    `json:"firstStr"` // jam pertama Dm ≥ ambang (per k), "-" bila tidak ada
	MaxStr   []string    `json:"maxStr"`   // jam Dm maksimum (per k), "-" bila Dm maks < 0
}

// ToCsv: CSV Menit,Dm_Bersih,Dm_Moderat,Dm_Kotor (8 desimal).
func (r KastnerResult) ToCsv() string {
	var sb strings.Builder
	sb.WriteString("Menit,Dm_Bersih,Dm_Moderat,Dm_Kotor\n")
	for i := range r.Menit {
		sb.WriteString(strconv.Itoa(r.Menit[i]))
		sb.WriteByte(',')
		sb.WriteString(toFixed(r.Dm[0][i], 8))
		sb.WriteByte(',')
		sb.WriteString(toFixed(r.Dm[1][i], 8))
		sb.WriteByte(',')
		sb.WriteString(toFixed(r.Dm[2][i], 8))
		sb.WriteByte('\n')
	}
	return sb.String()
}
