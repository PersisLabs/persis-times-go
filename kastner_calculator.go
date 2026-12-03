package persistimes

// KastnerCalculator: port objek KastnerCalculator (extras/kastner.ts): alias kompatibel dengan nama Dart
// KastnerCalculator.hitung / kastnerRun.
type kastnerCalculator struct{}

// KastnerCalculator: lihat kastnerCalculator.
var KastnerCalculator kastnerCalculator

// KastnerCalculatorAmbangDm: ambang "hilal pertama terlihat" (= KastnerAmbangDm).
const KastnerCalculatorAmbangDm = KastnerAmbangDm

// Hitung = Kastner.HitungKastner.
func (kastnerCalculator) Hitung(inp KastnerInput) (KastnerResult, error) {
	return Kastner.HitungKastner(inp)
}
