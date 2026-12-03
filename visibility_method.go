package persistimes

// VisibilityMethod: port tipe VisibilityMethod (extras/visibility-engine.ts): nama metode/kriteria yang dikenali
// mesin. API menerima string (TS: VisibilityMethod | string).
type VisibilityMethod string

const (
	VisibilityMethodOdeh        VisibilityMethod = "Odeh"
	VisibilityMethodYallop      VisibilityMethod = "Yallop"
	VisibilityMethodMaunder     VisibilityMethod = "Maunder"
	VisibilityMethodSaao        VisibilityMethod = "SAAO"
	VisibilityMethodBruin       VisibilityMethod = "Bruin"
	VisibilityMethodIrMabims    VisibilityMethod = "IR MABIMS"
	VisibilityMethodIrTurkiKhgt VisibilityMethod = "IR Turki/KHGT"
)
