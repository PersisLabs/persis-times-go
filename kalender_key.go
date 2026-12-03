package persistimes

// KalenderKey: port tipe KalenderKey (extras/hari-raya.ts): kunci kalender. API menerima string (nilai lain
// diperlakukan sebagai MABIMS); pakai string(KalenderKeyMabims).
type KalenderKey string

const (
	KalenderKeyMabims    KalenderKey = "mabims"
	KalenderKeyTurki     KalenderKey = "turki"
	KalenderKeyUmmulqura KalenderKey = "ummulqura"
)
