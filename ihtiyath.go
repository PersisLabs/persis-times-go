package persistimes

// Ihtiyath: ihtiyath (menit pengaman) per waktu salat, ditambahkan ke waktu hasil hisab lalu dibulatkan ke menit.
//
//	iht := persistimes.Ihtiyath{Subuh: 2, Magrib: 2, Isya: 2}
//	semua := persistimes.IhtiyathSemua(2)
//	ubah := semua
//	ubah.Isya = 7
//
// Nilai nol = tanpa ihtiyath (Java Ihtiyath.NONE); waktu yang tidak diisi bernilai 0. Seperti versi Dart, Duha
// memakai ihtiyath Syuruk dan Nisfu Lail memakai Magrib, jadi keduanya tidak punya isian sendiri.
type Ihtiyath struct {
	Subuh  int `json:"subuh"`
	Syuruk int `json:"syuruk"` // juga Duha
	Zuhur  int `json:"zuhur"`
	Asar   int `json:"asar"`
	Magrib int `json:"magrib"` // juga Nisfu Lail
	Isya   int `json:"isya"`
}

// IhtiyathSemua: ihtiyath yang sama untuk semua waktu.
func IhtiyathSemua(menit int) Ihtiyath {
	return Ihtiyath{Subuh: menit, Syuruk: menit, Zuhur: menit, Asar: menit, Magrib: menit, Isya: menit}
}
